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
		"id":            question.ID,
		"subject":       question.Subject,
		"grade":         question.Grade,
		"type":          question.Type,
		"stem":          question.Stem,
		"options":       question.Options,
		"correct_index": question.CorrectIndex,
		"source":        question.Source,
		"served_at":     store.TS(store.Now()),
	}
	if cfg.ShowExplanation && question.Explanation != "" {
		view["explanation"] = question.Explanation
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

	source := in.QuestionSource
	if source == "" {
		source = question.Source
	}
	answered := store.Now()
	if in.AnsweredAt != "" {
		if t, err := store.ParseTS(in.AnsweredAt); err == nil {
			answered = t
		}
	}
	if answered.After(store.Now().Add(time.Minute)) {
		answered = store.Now()
	}
	clientAttemptID := strings.TrimSpace(in.ClientAttemptID)
	if clientAttemptID == "" {
		clientAttemptID = randomID("catt")
	}

	correctIndex := question.CorrectIndex
	if in.ServeID != "" {
		if serve, err := h.st.Serve(in.ServeID); err == nil &&
			serve.DeviceID == device.ID && serve.ChildID == child.ID && serve.QuestionID == question.ID {
			correctIndex = serve.CorrectIndex
			h.st.ConsumeServe(serve.ID)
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
			errorsOut = append(errorsOut, gin.H{"client_attempt_id": in.ClientAttemptID, "message": msg})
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
	childID := in.ChildID
	if childID != "" {
		if _, err := h.resolveChild(device, childID); err != nil {
			return err
		}
	}
	source := in.Source
	if source == "" {
		source = "app"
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
	ok(c, gin.H{
		"server_time":    store.TS(store.Now()),
		"online":         true,
		"config_version": cfgVersion,
		"ws_online":      h.hub.Online(device.ID),
	})
}
