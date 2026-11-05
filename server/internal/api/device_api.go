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
	AttemptID       string `json:"attempt_id"`
	ClientAttemptID string `json:"client_attempt_id"`
	QuestionID      string `json:"question_id"`
	IsCorrect       bool   `json:"is_correct"`
	Duplicate       bool   `json:"duplicate"`
	ServerTime      string `json:"server_time"`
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
	question, err := h.quiz.Next(device, child, cfg)
	if err != nil {
		if err == quiz.ErrNoQuestion {
			c.AbortWithStatusJSON(422, envelope{Code: codeNoQuestion, Message: "no question available for this child", RequestID: requestID(c)})
			return
		}
		fail(c, err)
		return
	}

	view := gin.H{
		"id":        question.ID,
		"subject":   question.Subject,
		"grade":     question.Grade,
		"type":      question.Type,
		"stem":      question.Stem,
		"options":   question.Options,
		"source":    question.Source,
		"served_at": store.TS(store.Now()),
	}
	// 默认把判分留在服务端：TV 提交答案后调 /device/attempts/check，
	// 客户端在作答前拿不到正确下标，抓包也无法预知答案。
	// KIDSLOCK_EXPOSE_ANSWER=true 只用于兼容旧版 TV 的本地判分。
	if h.cfg.ExposeAnswer {
		view["correct_index"] = question.CorrectIndex
		if cfg.ShowExplanation && question.Explanation != "" {
			view["explanation"] = question.Explanation
		}
	} else {
		view["server_graded"] = true
	}
	if question.Difficulty != "" {
		view["difficulty"] = question.Difficulty
	}

	// 记录本次实际下发顺序，判分回查 serve，避免客户端篡改/选项错位。
	serveID, err := h.st.CreateServe(device.ID, child.ID, question.ID, question.CorrectIndex)
	if err != nil {
		fail(c, err)
		return
	}
	view["serve_id"] = serveID

	pending, _ := h.st.WrongCount(child.ID)
	ok(c, gin.H{
		"question":       view,
		"config_version": cfg.Version,
		"wrong_pending":  pending,
		"today_usage":    usage,
		// 单位秒，TV 可直接换算成「今日已用 x/60 分钟」。
		"daily_limit_seconds": cfg.DailyLimitMinutes * 60,
	})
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
	return &attemptResult{
		AttemptID:       stored.ID,
		ClientAttemptID: stored.ClientAttemptID,
		QuestionID:      stored.QuestionID,
		IsCorrect:       stored.IsCorrect,
		Duplicate:       !inserted,
		ServerTime:      store.TS(store.Now()),
	}, nil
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
	h.st.TouchDevice(device.ID)
	cfgVersion := 0
	if cfg, err := h.st.Config(device.ID); err == nil {
		cfgVersion = cfg.Version
	}
	online := h.hub.Online(device.ID)
	ok(c, gin.H{
		"server_time":    store.TS(store.Now()),
		"online":         online,
		"config_version": cfgVersion,
		"ws_online":      online,
	})
}
