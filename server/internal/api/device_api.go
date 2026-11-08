package api

import (
	"errors"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"kidslock/server/internal/quiz"
	"kidslock/server/internal/store"
)

type attemptInput struct {
	ClientAttemptID string `json:"client_attempt_id"`
	ChildID         string `json:"child_id"`
	QuestionID      string `json:"question_id"`
	QuestionSource  string `json:"question_source"`
	ServeID         string `json:"serve_id"`
	AnswerIndex     *int   `json:"answer_index"`
	DurationMs      int    `json:"duration_ms"`
	AnsweredAt      string `json:"answered_at"`
	Offline         bool   `json:"offline"`
}

type attemptResult struct {
	AttemptID       string              `json:"attempt_id"`
	ClientAttemptID string              `json:"client_attempt_id"`
	QuestionID      string              `json:"question_id"`
	IsCorrect       bool                `json:"is_correct"`
	Duplicate       bool                `json:"duplicate"`
	ServerTime      string              `json:"server_time"`
	Study           *store.StudyOutcome `json:"study,omitempty"`
}

type quizNextReq struct {
	ChildID string `json:"child_id"`
}

func (h *Handler) resolveChild(device *store.Device, childID string) (*store.Child, error) {
	if device.FamilyID == nil {
		return nil, forbidden("device is not bound")
	}
	if childID == "" && device.DefaultChildID != nil {
		childID = *device.DefaultChildID
	}
	if childID == "" {
		return nil, badRequest("child_id required")
	}
	child, err := h.st.Child(*device.FamilyID, childID)
	if err != nil {
		return nil, notFound("child not found")
	}
	return child, nil
}

func (h *Handler) quizNext(c *gin.Context) {
	var req quizNextReq
	_ = c.ShouldBindJSON(&req)
	device, err := h.deviceFromCtx(c)
	if err != nil {
		fail(c, unauthorized("device not found"))
		return
	}
	child, err := h.resolveChild(device, req.ChildID)
	if err != nil {
		fail(c, err)
		return
	}
	cfg, err := h.st.Config(device.ID)
	if err != nil {
		fail(c, err)
		return
	}
	// 每日上限的熔断点必须在服务端：TV 上报的 daily_used_seconds 只作参考，
	// 真正判定读服务端累计值（含未结算会话），否则拔网线或报 0 即可无限观看。
	usage, err := h.st.UsageToday(child.ID)
	if err != nil {
		fail(c, err)
		return
	}
	if cfg.DailyLimitMinutes > 0 && usage.WatchedSeconds >= cfg.DailyLimitMinutes*60 {
		fail(c, dailyLimitErr("daily limit reached"))
		return
	}
	if err := h.checkStudyDailyGate(child.ID, cfg); err != nil {
		fail(c, err)
		return
	}
	pick, err := h.quiz.NextWithContext(device, child, cfg)
	if err != nil {
		if err == quiz.ErrNoQuestion {
			c.AbortWithStatusJSON(422, envelope{Code: codeNoQuestion, Message: "no question available for this child", RequestID: requestID(c)})
			return
		}
		fail(c, err)
		return
	}

	view := h.questionView(pick.Question, cfg)
	// 记录本次实际下发顺序与出题语境，判分回查 serve，避免客户端篡改或把加练题报成普通题。
	serveID, err := h.st.CreateServeWithContext(device.ID, child.ID, pick.Question.ID, pick.Question.CorrectIndex, pick.Kind)
	if err != nil {
		fail(c, err)
		return
	}
	view["serve_id"] = serveID

	pending, _ := h.st.WrongCount(child.ID)
	resp := gin.H{
		"question":       view,
		"config_version": cfg.Version,
		"wrong_pending":  pending,
		"today_usage":    usage,
		// 单位秒，TV 可直接换算成「今日已用 x/60 分钟」。
		"daily_limit_seconds": cfg.DailyLimitMinutes * 60,
	}
	h.attachStudySummary(resp, child.ID, cfg, pick.Kind)
	ok(c, resp)
}

// attachStudySummary 给旧接口附加学习计划字段。旧版 TV 不认识这些字段也不会报错，
// 新端可据此显示「今日第几组 / 还差几道加练 / 有多少到期复习 / 可领多少分钟」。
func (h *Handler) attachStudySummary(resp gin.H, childID string, cfg *store.Config, kind string) {
	if !cfg.StudyPlan.Enabled() {
		return
	}
	today, err := h.st.StudyToday(childID, cfg.QuestionGroupID, cfg.StudyPlan, store.Now())
	if err != nil {
		return
	}
	resp["study"] = today
	resp["question_kind"] = kind
}

// questionView 统一单题/整组下发的题目视图；默认不下发正确答案。
func (h *Handler) questionView(q *store.Question, cfg *store.Config) gin.H {
	view := gin.H{
		"id":        q.ID,
		"subject":   q.Subject,
		"grade":     q.Grade,
		"type":      q.Type,
		"stem":      q.Stem,
		"options":   q.Options,
		"source":    q.Source,
		"served_at": store.TS(store.Now()),
	}
	// 默认把判分留在服务端：客户端在作答前拿不到正确下标，抓包也无法预知答案。
	// KIDSLOCK_EXPOSE_ANSWER=true 只用于兼容旧版 TV 的本地判分。
	if h.cfg.ExposeAnswer {
		view["correct_index"] = q.CorrectIndex
		if cfg.ShowExplanation && q.Explanation != "" {
			view["explanation"] = q.Explanation
		}
	} else {
		view["server_graded"] = true
	}
	if q.Difficulty != "" {
		view["difficulty"] = q.Difficulty
	}
	view["stars"] = q.Stars
	return view
}

type quizGroupReq struct {
	ChildID string `json:"child_id"`
	Count   int    `json:"count"`
}

// quizGroup 一次下发一整组题（按组闯关）。
// 旧接口 /device/quiz/next 保持逐题不变，TV 端无需改动即可继续工作；
// 新端可用本接口一次拿到 N 题，每题仍带独立 serve_id，判分链路完全复用。
func (h *Handler) quizGroup(c *gin.Context) {
	var req quizGroupReq
	_ = c.ShouldBindJSON(&req)
	device, err := h.deviceFromCtx(c)
	if err != nil {
		fail(c, unauthorized("device not found"))
		return
	}
	child, err := h.resolveChild(device, req.ChildID)
	if err != nil {
		fail(c, err)
		return
	}
	cfg, err := h.st.Config(device.ID)
	if err != nil {
		fail(c, err)
		return
	}
	// 与单题接口一致的每日上限熔断，避免换一个接口就能绕过限额。
	usage, err := h.st.UsageToday(child.ID)
	if err != nil {
		fail(c, err)
		return
	}
	if cfg.DailyLimitMinutes > 0 && usage.WatchedSeconds >= cfg.DailyLimitMinutes*60 {
		fail(c, dailyLimitErr("daily limit reached"))
		return
	}
	// 与单题接口一致的每日组数熔断，避免换一个接口就能绕过计划上限。
	if err := h.checkStudyDailyGate(child.ID, cfg); err != nil {
		fail(c, err)
		return
	}

	count := req.Count
	if count <= 0 {
		count = cfg.GroupSize
	}
	questions, err := h.quiz.NextGroup(device, child, cfg, count)
	if err != nil {
		if err == quiz.ErrNoQuestion {
			c.AbortWithStatusJSON(422, envelope{Code: codeNoQuestion, Message: "no question available for this child", RequestID: requestID(c)})
			return
		}
		fail(c, err)
		return
	}

	views := make([]gin.H, 0, len(questions))
	serveIDs := make([]string, 0, len(questions))
	for i := range questions {
		q := &questions[i]
		view := h.questionView(q, cfg)
		serveID, err := h.st.CreateServeWithContext(device.ID, child.ID, q.ID, q.CorrectIndex, "normal")
		if err != nil {
			fail(c, err)
			return
		}
		view["serve_id"] = serveID
		views = append(views, view)
		serveIDs = append(serveIDs, serveID)
	}

	group := gin.H{
		"id": cfg.QuestionGroupID, "size": len(views),
		"pass_ratio": cfg.PassRatio, "required_correct": requiredCorrect(len(views), cfg.PassRatio),
	}
	if cfg.QuestionGroupID != "" {
		if g, err := h.st.GroupByID(cfg.QuestionGroupID, "", false); err == nil {
			group["name"] = g.Name
			group["subject"] = g.Subject
			group["chapter"] = g.Chapter
		}
	}

	pending, _ := h.st.WrongCount(child.ID)
	resp := gin.H{
		"group":               group,
		"questions":           views,
		"serve_ids":           serveIDs,
		"config_version":      cfg.Version,
		"wrong_pending":       pending,
		"today_usage":         usage,
		"daily_limit_seconds": cfg.DailyLimitMinutes * 60,
	}
	h.attachStudySummary(resp, child.ID, cfg, "normal")
	ok(c, resp)
}

// requiredCorrect 把「答对比例」换算成至少答对几题（向上取整，至少 1 题）。
func requiredCorrect(size int, ratio float64) int {
	if size <= 0 {
		return 0
	}
	n := int(float64(size)*ratio + 0.999999)
	if n < 1 {
		n = 1
	}
	if n > size {
		n = size
	}
	return n
}

func (h *Handler) submitAttempt(device *store.Device, in attemptInput) (*attemptResult, error) {
	child, err := h.resolveChild(device, in.ChildID)
	if err != nil {
		return nil, err
	}
	if in.QuestionID == "" {
		return nil, badRequest("question_id required")
	}
	question, err := h.st.QuestionByID(in.QuestionID)
	if err != nil {
		return nil, notFound("question not found")
	}
	if question.Status != "active" {
		return nil, badRequest("question is not active")
	}
	if question.FamilyID != nil && device.FamilyID != nil && *question.FamilyID != *device.FamilyID {
		return nil, forbidden("question not visible to this family")
	}
	if in.AnswerIndex == nil {
		return nil, badRequest("answer_index required")
	}
	if *in.AnswerIndex < 0 || *in.AnswerIndex >= len(question.Options) {
		return nil, badRequest("answer_index out of range")
	}
	if in.DurationMs < 0 || in.DurationMs > 3600000 {
		return nil, badRequest("duration_ms out of range")
	}

	// 幂等优先：弱网重发同一 client_attempt_id 时直接回放上次结果，
	// 不能因为 serve 已被消费而失败，否则会丢掉孩子的真实答题记录。
	if existing, ierr := h.st.AttemptByClientID(in.ClientAttemptID); ierr != nil {
		return nil, ierr
	} else if existing != nil {
		if existing.DeviceID != device.ID {
			return nil, conflict("client_attempt_id already used by another device")
		}
		return &attemptResult{
			AttemptID:       existing.ID,
			ClientAttemptID: existing.ClientAttemptID,
			QuestionID:      existing.QuestionID,
			IsCorrect:       existing.IsCorrect,
			Duplicate:       true,
			ServerTime:      store.TS(store.Now()),
		}, nil
	}

	// 题目来源一律以库里为准：客户端伪造 source 会让错题本 JOIN 不上，
	// 直接破坏 24h/48h 回流。
	source := question.Source
	answered := store.Now()
	if in.AnsweredAt != "" {
		if t, err := store.ParseTS(in.AnsweredAt); err == nil {
			answered = t
		}
	}
	now := store.Now()
	if answered.After(now.Add(time.Minute)) || answered.Before(now.Add(-24*time.Hour)) {
		answered = now
	}
	clientAttemptID := strings.TrimSpace(in.ClientAttemptID)
	if clientAttemptID == "" {
		clientAttemptID = randomID("catt")
	}

	correctIndex := question.CorrectIndex
	if in.ServeID != "" {
		serve, err := h.st.Serve(in.ServeID)
		if err != nil || serve.DeviceID != device.ID || serve.ChildID != child.ID || serve.QuestionID != question.ID {
			return nil, badRequest("invalid serve_id")
		}
		correctIndex = serve.CorrectIndex
		consumed, cerr := h.st.ConsumeServe(serve.ID)
		if cerr != nil {
			return nil, cerr
		}
		if !consumed {
			return nil, badRequest("serve_id already used")
		}
	}

	cfg, err := h.st.Config(device.ID)
	if err != nil {
		return nil, err
	}
	attempt := store.Attempt{
		ID:              randomID("att"),
		DeviceID:        device.ID,
		ChildID:         child.ID,
		QuestionID:      question.ID,
		QuestionSource:  source,
		AnswerIndex:     *in.AnswerIndex,
		IsCorrect:       *in.AnswerIndex == correctIndex,
		DurationMs:      in.DurationMs,
		AnsweredAt:      store.TS(answered),
		Offline:         in.Offline,
		ClientAttemptID: clientAttemptID,
	}
	inserted, stored, err := h.st.InsertAttempt(attempt, cfg.MasteryThreshold)
	if err != nil {
		return nil, err
	}
	result := &attemptResult{
		AttemptID:       stored.ID,
		ClientAttemptID: stored.ClientAttemptID,
		QuestionID:      stored.QuestionID,
		IsCorrect:       stored.IsCorrect,
		Duplicate:       !inserted,
		ServerTime:      store.TS(store.Now()),
	}
	// 学习计划结算以服务端 attempt_id 幂等：弱网重发回放旧结果时，
	// ledger 命中后只返回当前快照，不会重复扣加练池或重复累计奖励。
	if cfg.StudyPlan.Enabled() {
		kind := "normal"
		if in.ServeID != "" {
			kind = h.st.ServeContext(in.ServeID)
		}
		outcome, err := h.st.RecordStudyAnswer(child.ID, question.ID, question.Stars, stored.IsCorrect,
			kind, cfg.QuestionGroupID, cfg.StudyPlan, store.Now(), stored.ID)
		if err != nil {
			return nil, err
		}
		result.Study = outcome
	}
	return result, nil
}

func (h *Handler) submitAttemptREST(c *gin.Context) {
	device, err := h.deviceFromCtx(c)
	if err != nil {
		fail(c, unauthorized("device not found"))
		return
	}
	var in attemptInput
	if err := c.ShouldBindJSON(&in); err != nil {
		fail(c, badRequest("invalid json body"))
		return
	}
	result, err := h.submitAttempt(device, in)
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, result)
}

// checkAttempt 是在线题的同步判分入口。只有持有本次 serve_id 的设备能调用，
// 且判分结果只在作答之后返回，避免把答案变成"题目下发即可读"的明文。
func (h *Handler) checkAttempt(c *gin.Context) {
	device, err := h.deviceFromCtx(c)
	if err != nil {
		fail(c, unauthorized("device not found"))
		return
	}
	var in attemptInput
	if err := c.ShouldBindJSON(&in); err != nil {
		fail(c, badRequest("invalid json body"))
		return
	}
	if in.ServeID == "" {
		fail(c, badRequest("serve_id required for server grading"))
		return
	}
	serve, err := h.st.Serve(in.ServeID)
	if err != nil || serve.DeviceID != device.ID || serve.QuestionID != in.QuestionID {
		fail(c, badRequest("invalid serve_id"))
		return
	}
	correctIndex := serve.CorrectIndex
	question, err := h.st.QuestionByID(in.QuestionID)
	if err != nil {
		fail(c, notFound("question not found"))
		return
	}
	result, err := h.submitAttempt(device, in)
	if err != nil {
		fail(c, err)
		return
	}
	out := gin.H{
		"attempt_id":    result.AttemptID,
		"is_correct":    result.IsCorrect,
		"duplicate":     result.Duplicate,
		"correct_index": correctIndex,
		"server_time":   result.ServerTime,
	}
	if result.Study != nil {
		out["study"] = result.Study
	}
	// 家长关掉「答错显示解析」后，判分接口也不能把解析发下去，
	// 否则出题时裁剪、判分时又给回来，等于没关。
	if question.Explanation != "" {
		if cfg, cfgErr := h.st.Config(device.ID); cfgErr == nil && cfg.ShowExplanation {
			out["explanation"] = question.Explanation
		}
	}
	ok(c, out)
}

type batchAttemptsReq struct {
	Attempts []attemptInput `json:"attempts"`
}

func (h *Handler) submitAttemptBatch(c *gin.Context) {
	device, err := h.deviceFromCtx(c)
	if err != nil {
		fail(c, unauthorized("device not found"))
		return
	}
	var req batchAttemptsReq
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, badRequest("invalid json body"))
		return
	}
	if len(req.Attempts) == 0 {
		fail(c, badRequest("attempts must not be empty"))
		return
	}
	if len(req.Attempts) > 200 {
		fail(c, badRequest("at most 200 attempts per batch"))
		return
	}

	results := make([]attemptResult, 0, len(req.Attempts))
	errorsOut := make([]gin.H, 0)
	for _, in := range req.Attempts {
		r, err := h.submitAttempt(device, in)
		if err != nil {
			var ae *apiError
			msg := err.Error()
			if errors.As(err, &ae) {
				msg = ae.Msg
			}
			// 只有确定性校验错误才出队；存储类临时错误保留在队列里重试。
			errorsOut = append(errorsOut, gin.H{
				"client_attempt_id": in.ClientAttemptID,
				"message":           msg,
				"retryable":         ae == nil,
			})
			continue
		}
		results = append(results, *r)
	}
	ok(c, gin.H{"results": results, "errors": errorsOut, "server_time": store.TS(store.Now())})
}

type stateInput struct {
	Phase            string `json:"phase"`
	ChildID          string `json:"child_id"`
	RemainingSeconds int    `json:"remaining_seconds"`
	DailyUsedSeconds int    `json:"daily_used_seconds"`
	SessionStartedAt string `json:"session_started_at"`
	Source           string `json:"source"`
	Offline          bool   `json:"offline"`
}

var allowedPhases = map[string]bool{
	"idle": true, "locked": true, "unlocked": true, "verifying": true, "temp_unlocked": true, "paused": true,
}

func (h *Handler) reportState(device *store.Device, in stateInput) error {
	if !allowedPhases[in.Phase] {
		return badRequest("invalid phase")
	}
	if in.RemainingSeconds < 0 || in.RemainingSeconds > 24*3600 ||
		in.DailyUsedSeconds < 0 || in.DailyUsedSeconds > 24*3600 {
		return badRequest("state counters out of range")
	}
	// TV 未显式带 child_id 时按设备默认孩子补齐，否则 watch_sessions /
	// daily_usage.unlock_count 永远不会产生（家长端今日报告缺数据）。
	childID := in.ChildID
	if childID == "" {
		if child, err := h.resolveChild(device, ""); err == nil {
			childID = child.ID
		}
	} else if _, err := h.resolveChild(device, childID); err != nil {
		return err
	}
	source := in.Source
	if source == "" {
		source = "app"
	}
	// 用量以服务端为准：TV 上报 0 也只是「本地没记」，不能覆盖账本。
	if childID != "" {
		if usage, uerr := h.st.UsageToday(childID); uerr == nil {
			in.DailyUsedSeconds = usage.WatchedSeconds
		}
	}
	if err := h.st.ReportState(device.ID, childID, in.Phase, in.RemainingSeconds, in.DailyUsedSeconds, in.SessionStartedAt, source, in.Offline); err != nil {
		return err
	}
	h.publishDeviceState(device)
	return nil
}

func (h *Handler) reportStateREST(c *gin.Context) {
	device, err := h.deviceFromCtx(c)
	if err != nil {
		fail(c, unauthorized("device not found"))
		return
	}
	var in stateInput
	if err := c.ShouldBindJSON(&in); err != nil {
		fail(c, badRequest("invalid json body"))
		return
	}
	if err := h.reportState(device, in); err != nil {
		fail(c, err)
		return
	}
	var usage any
	if child, err := h.resolveChild(device, in.ChildID); err == nil {
		usage, _ = h.st.UsageToday(child.ID)
	}
	ok(c, gin.H{"server_time": store.TS(store.Now()), "today_usage": usage})
}

func (h *Handler) heartbeat(c *gin.Context) {
	device, err := h.deviceFromCtx(c)
	if err != nil {
		fail(c, unauthorized("device not found"))
		return
	}
	// 旧版 TV 心跳体是空 JSON：解析失败不能影响在线判定，只有带了健康字段才落库。
	health, hasHealth, parseErr := parseHeartbeatInput(c)
	if parseErr != nil {
		fail(c, parseErr)
		return
	}
	h.st.TouchDevice(device.ID)
	saved := false
	if hasHealth {
		if err := h.st.SaveDeviceHealth(device.ID, health); err != nil {
			fail(c, err)
			return
		}
		saved = true
	}
	cfgVersion := 0
	if cfg, err := h.st.Config(device.ID); err == nil {
		cfgVersion = cfg.Version
	}
	online := h.hub.Online(device.ID)
	resp := gin.H{
		"server_time":    store.TS(store.Now()),
		"online":         online,
		"config_version": cfgVersion,
		"ws_online":      online,
		"health_saved":   saved,
	}
	// 顺带回传最新发布，TV 后续要显示「有新版本」时无需再发一次请求。
	if release, err := h.st.LatestAppRelease("tv"); err == nil && release != nil {
		current := health.AppVersion
		if current == "" && device.AppVersion != nil {
			current = *device.AppVersion
		}
		resp["release"] = releaseView(release, current)
	}
	ok(c, resp)
}
