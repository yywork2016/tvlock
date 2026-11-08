package api

import (
	"encoding/json"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"kidslock/server/internal/ai"
	"kidslock/server/internal/store"
)

// 题组与 AI 出题/审题接口。
//
// 借鉴 StudyOnTV 的两个做法，但按本项目的「云端 + 多家庭」架构做了调整：
//   1. 题目按组组建：题组可整体复用，家长可选择一台设备只从某个组出题；
//   2. AI 出题/审题：StudyOnTV 是「把接口说明发给外部 Agent，由 Agent 写设备」，
//      本项目改由服务端直连 DeepSeek，且生成结果先进待审草稿，绝不直接进孩子端。
//
// familyID == "" 表示运营后台视角（可见全部、草稿/题组为全局），
// 家长端一律传真实家庭 ID，Storage 层负责可见性过滤。

// ---------------------------------------------------------------------------
// 题组
// ---------------------------------------------------------------------------

type groupReq struct {
	Name        string  `json:"name"`
	Subject     string  `json:"subject"`
	Grade       int     `json:"grade"`
	Chapter     string  `json:"chapter"`
	Description string  `json:"description"`
	GroupSize   int     `json:"group_size"`
	PassRatio   float64 `json:"pass_ratio"`
}

func (r groupReq) toInput(familyID string) (store.GroupInput, error) {
	in := store.GroupInput{
		Name:        strings.TrimSpace(r.Name),
		Subject:     strings.TrimSpace(r.Subject),
		Grade:       r.Grade,
		Chapter:     strings.TrimSpace(r.Chapter),
		Description: strings.TrimSpace(r.Description),
		GroupSize:   r.GroupSize,
		PassRatio:   r.PassRatio,
	}
	if in.Name == "" {
		return in, badRequest("group name is required")
	}
	if in.Subject != "" && !allowedSubjects[in.Subject] {
		return in, badRequest("subject is not in allowedSubjects")
	}
	if in.Grade < 0 || in.Grade > 9 {
		return in, badRequest("grade must be 0-9")
	}
	if in.GroupSize <= 0 || in.GroupSize > 20 {
		return in, badRequest("group_size must be 1-20")
	}
	if in.PassRatio <= 0 || in.PassRatio > 1 {
		return in, badRequest("pass_ratio must be 0-1")
	}
	if familyID != "" {
		fid := familyID
		in.FamilyID = &fid
	}
	return in, nil
}

func groupFilterFromQuery(c *gin.Context) store.GroupFilter {
	grade := -1
	if raw := c.Query("grade"); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil {
			grade = n
		}
	}
	page, pageSize, _ := pageParams(c)
	return store.GroupFilter{
		Subject:  c.Query("subject"),
		Grade:    grade,
		Status:   c.Query("status"),
		Keyword:  c.Query("keyword"),
		Page:     page,
		PageSize: pageSize,
	}
}

func (h *Handler) handleListGroups(c *gin.Context, familyID string) {
	items, total, err := h.st.ListGroups(familyID, groupFilterFromQuery(c))
	if err != nil {
		fail(c, err)
		return
	}
	_, pageSize, _ := pageParams(c)
	page, _, _ := pageParams(c)
	paged(c, items, total, page, pageSize)
}

func (h *Handler) handleGetGroup(c *gin.Context, familyID string) {
	g, err := h.st.GroupByID(c.Param("id"), familyID, true)
	if err != nil {
		fail(c, notFound("question group not found"))
		return
	}
	ok(c, g)
}

func (h *Handler) handleCreateGroup(c *gin.Context, familyID string) {
	var req groupReq
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, badRequest("invalid json body"))
		return
	}
	in, err := req.toInput(familyID)
	if err != nil {
		fail(c, err)
		return
	}
	g, err := h.st.CreateGroup(in)
	if err != nil {
		fail(c, badRequest(err.Error()))
		return
	}
	h.auditActor(c, familyID, "question_group.create", g.ID, gin.H{"name": g.Name})
	ok(c, g)
}

func (h *Handler) handleUpdateGroup(c *gin.Context, familyID string) {
	var req groupReq
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, badRequest("invalid json body"))
		return
	}
	in, err := req.toInput(familyID)
	if err != nil {
		fail(c, err)
		return
	}
	g, err := h.st.UpdateGroup(c.Param("id"), familyID, in)
	if err != nil {
		fail(c, notFound(err.Error()))
		return
	}
	h.auditActor(c, familyID, "question_group.update", g.ID, gin.H{"name": g.Name})
	ok(c, g)
}

func (h *Handler) handleDeleteGroup(c *gin.Context, familyID string) {
	if err := h.st.SetGroupStatus(c.Param("id"), familyID, "inactive"); err != nil {
		fail(c, notFound(err.Error()))
		return
	}
	h.auditActor(c, familyID, "question_group.deactivate", c.Param("id"), nil)
	ok(c, gin.H{"id": c.Param("id"), "status": "inactive"})
}

func (h *Handler) handleAddGroupItems(c *gin.Context, familyID string) {
	var req struct {
		QuestionIDs []string `json:"question_ids"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, badRequest("invalid json body"))
		return
	}
	if len(req.QuestionIDs) == 0 || len(req.QuestionIDs) > 200 {
		fail(c, badRequest("question_ids must be 1-200 items"))
		return
	}
	id := c.Param("id")
	g, err := h.st.GroupByID(id, familyID, false)
	if err != nil {
		fail(c, notFound("question group not found"))
		return
	}
	// 内置组只能由运营后台维护；家长不能往全局组里塞私有题目。
	if g.FamilyID == nil && familyID != "" {
		fail(c, forbidden("builtin group is read-only for families"))
		return
	}
	added, err := h.st.AddGroupItems(id, req.QuestionIDs)
	if err != nil {
		fail(c, err)
		return
	}
	h.auditActor(c, familyID, "question_group.items.add", id, gin.H{"added": added})
	out, err := h.st.GroupByID(id, familyID, true)
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, gin.H{"added": added, "group": out})
}

func (h *Handler) handleRemoveGroupItem(c *gin.Context, familyID string) {
	id := c.Param("id")
	g, err := h.st.GroupByID(id, familyID, false)
	if err != nil {
		fail(c, notFound("question group not found"))
		return
	}
	if g.FamilyID == nil && familyID != "" {
		fail(c, forbidden("builtin group is read-only for families"))
		return
	}
	if err := h.st.RemoveGroupItem(id, c.Param("qid")); err != nil {
		fail(c, err)
		return
	}
	h.auditActor(c, familyID, "question_group.items.remove", id, gin.H{"question_id": c.Param("qid")})
	ok(c, gin.H{"id": id, "removed": c.Param("qid")})
}

// auditActor 按调用来源写审计日志：运营后台记录管理员账号，家长端记录家庭 ID。
func (h *Handler) auditActor(c *gin.Context, familyID, action, target string, payload any) {
	actorType, actorID := "parent", familyID
	if familyID == "" {
		actorType, actorID = "admin", h.adminFromCtx(c)
	}
	h.audit(actorType, actorID, action, target, payload, c.ClientIP())
}

// ---------------------------------------------------------------------------
// AI 出题 / 审题 / 草稿审批
// ---------------------------------------------------------------------------

type aiGenerateReq struct {
	Subject    string `json:"subject"`
	Grade      int    `json:"grade"`
	Chapter    string `json:"chapter"`
	Topic      string `json:"topic"`
	Count      int    `json:"count"`
	Difficulty string `json:"difficulty"`
	// Review 默认开启：生成后立刻让模型做一轮语义审题，结论写进草稿。
	// 显式传 false 可只生成、省一次调用。
	Review  *bool  `json:"review"`
	GroupID string `json:"group_id"`
}

func (h *Handler) handleAIStatus(c *gin.Context) {
	model := h.cfg.DeepSeekModel
	if model == "" {
		model = "deepseek-chat"
	}
	ok(c, gin.H{
		"configured": h.aiSvc.Ready(),
		"provider":   "deepseek-compatible",
		"model":      model,
		"features":   []string{"generate", "review", "draft", "approve"},
		"notice":     "开启后题目与解析会发送给你配置的模型服务；API Key 只保存在服务端环境变量中。",
	})
}

func (h *Handler) handleAIGenerate(c *gin.Context, familyID string) {
	if !h.aiSvc.Ready() {
		fail(c, unavailable("AI 服务未配置：请设置 KIDSLOCK_DEEPSEEK_API_KEY"))
		return
	}
	var req aiGenerateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, badRequest("invalid json body"))
		return
	}
	if req.Count <= 0 {
		req.Count = 5
	}
	if req.Grade == 0 {
		req.Grade = 8
	}
	if req.GroupID != "" {
		g, err := h.st.GroupByID(req.GroupID, familyID, false)
		if err != nil || g.Status != "active" {
			fail(c, badRequest("question group not found"))
			return
		}
	}
	// 把同科目同年级的已有题干交给模型避重，最多 40 条。
	existing, err := h.st.StemsForSubjectGrade(req.Subject, req.Grade, 40)
	if err != nil {
		fail(c, err)
		return
	}
	spec := ai.GenerateSpec{
		Subject: req.Subject, Grade: req.Grade, Chapter: req.Chapter,
		Topic: req.Topic, Count: req.Count, Difficulty: req.Difficulty,
		ExcludeStems: existing,
	}
	drafts, warnings, err := h.aiSvc.Generate(c.Request.Context(), spec, allowedSubjects)
	if err != nil {
		fail(c, unavailable(err.Error()))
		return
	}

	withReview := req.Review == nil || *req.Review
	var reviews []ai.ReviewResult
	if withReview {
		reviews, err = h.aiSvc.Review(c.Request.Context(), drafts)
		if err != nil {
			// 审题失败不丢已经生成好的题，降级为「待人工复核」并如实告知。
			warnings = append(warnings, "AI 审题未完成："+err.Error())
			reviews = nil
		}
	}

	questions := make([]json.RawMessage, 0, len(drafts))
	reviewJSON := make([]json.RawMessage, 0, len(drafts))
	for i, d := range drafts {
		b, _ := json.Marshal(d)
		questions = append(questions, b)
		r := json.RawMessage(`{}`)
		if i < len(reviews) {
			if rb, err := json.Marshal(reviews[i]); err == nil {
				r = rb
			}
		}
		reviewJSON = append(reviewJSON, r)
	}
	var fid *string
	if familyID != "" {
		v := familyID
		fid = &v
	}
	batchID := "aib_" + uuid.NewString()
	created, err := h.st.CreateDrafts(batchID, fid, questions, reviewJSON)
	if err != nil {
		fail(c, err)
		return
	}
	h.auditActor(c, familyID, "ai.generate", batchID,
		gin.H{"count": len(created), "subject": req.Subject, "grade": req.Grade, "warnings": warnings})
	ok(c, gin.H{
		"batch_id": batchID,
		"count":    len(created),
		"drafts":   created,
		"reviews":  reviews,
		"warnings": warnings,
		"group_id": req.GroupID,
	})
}

type aiReviewReq struct {
	Questions []ai.QuestionDraft `json:"questions"`
	DraftIDs  []string           `json:"draft_ids"`
}

func (h *Handler) handleAIReview(c *gin.Context, familyID string) {
	if !h.aiSvc.Ready() {
		fail(c, unavailable("AI 服务未配置：请设置 KIDSLOCK_DEEPSEEK_API_KEY"))
		return
	}
	var req aiReviewReq
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, badRequest("invalid json body"))
		return
	}
	drafts := append([]ai.QuestionDraft(nil), req.Questions...)
	ids := append([]string(nil), req.DraftIDs...)
	// 按草稿 ID 审题时，从库里读回原始题目并把结论写回草稿。
	for _, id := range ids {
		d, err := h.st.DraftByID(id, familyID)
		if err != nil {
			fail(c, notFound("draft not found: "+id))
			return
		}
		var q ai.QuestionDraft
		if err := json.Unmarshal(d.Question, &q); err != nil {
			fail(c, badRequest("draft payload is invalid"))
			return
		}
		drafts = append(drafts, q)
	}
	if len(drafts) == 0 || len(drafts) > 20 {
		fail(c, badRequest("review count must be 1-20"))
		return
	}
	results, err := h.aiSvc.Review(c.Request.Context(), drafts)
	if err != nil {
		fail(c, unavailable(err.Error()))
		return
	}
	for i, id := range ids {
		if i >= len(results) {
			break
		}
		if b, err := json.Marshal(results[i]); err == nil {
			_ = h.st.UpdateDraftReview(id, b)
		}
	}
	h.auditActor(c, familyID, "ai.review", "", gin.H{"count": len(results)})
	ok(c, gin.H{"results": results})
}

func (h *Handler) handleAIDrafts(c *gin.Context, familyID string) {
	page, pageSize, _ := pageParams(c)
	items, total, err := h.st.ListDrafts(familyID, c.Query("status"), page, pageSize)
	if err != nil {
		fail(c, err)
		return
	}
	paged(c, items, total, page, pageSize)
}

type aiApproveReq struct {
	GroupID string `json:"group_id"`
}

func (h *Handler) handleAIApprove(c *gin.Context, familyID string) {
	var req aiApproveReq
	_ = c.ShouldBindJSON(&req)
	id := c.Param("id")
	d, err := h.st.DraftByID(id, familyID)
	if err != nil {
		fail(c, notFound("draft not found"))
		return
	}
	if d.Status != "pending" {
		fail(c, conflict("draft is not pending"))
		return
	}
	if req.GroupID != "" {
		g, err := h.st.GroupByID(req.GroupID, familyID, false)
		if err != nil || g.Status != "active" {
			fail(c, badRequest("question group not found"))
			return
		}
	}
	var draft ai.QuestionDraft
	if err := json.Unmarshal(d.Question, &draft); err != nil {
		fail(c, badRequest("draft payload is invalid"))
		return
	}
	// 审批时再走一遍后台题目表单的完整校验，模型输出与人工编辑共用同一个门槛。
	in, err := (parentQuestionReq{
		Subject: draft.Subject, Grade: draft.Grade, Type: draft.Type, Stem: draft.Stem,
		Options: draft.Options, CorrectIndex: draft.CorrectIndex,
		Explanation: draft.Explanation, Difficulty: draft.Difficulty, Status: "active",
	}).validate()
	if err != nil {
		fail(c, err)
		return
	}
	in.Chapter, in.Topic = draft.Chapter, draft.Topic
	var fid *string
	if familyID != "" {
		v := familyID
		fid = &v
	}
	q, err := h.st.ApproveDraft(id, in, req.GroupID, fid)
	if err != nil {
		fail(c, conflict(err.Error()))
		return
	}
	h.auditActor(c, familyID, "ai.draft.approve", id, gin.H{"question_id": q.ID, "group_id": req.GroupID})
	ok(c, gin.H{"draft_id": id, "status": "approved", "question": q, "group_id": req.GroupID})
}

func (h *Handler) handleAIReject(c *gin.Context, familyID string) {
	if _, err := h.st.DraftByID(c.Param("id"), familyID); err != nil {
		fail(c, notFound("draft not found"))
		return
	}
	if err := h.st.RejectDraft(c.Param("id")); err != nil {
		fail(c, err)
		return
	}
	h.auditActor(c, familyID, "ai.draft.reject", c.Param("id"), nil)
	ok(c, gin.H{"id": c.Param("id"), "status": "rejected"})
}

// 路由注册：scope="" 是运营后台（全局视角），"family" 是家长端（按家庭隔离）。
// 两端共用同一套 handler，避免运营后台与家长端的行为逐渐漂移。
func routeFamilyID(h *Handler, scope string) func(*gin.Context) string {
	return func(c *gin.Context) string {
		if scope == "" {
			return ""
		}
		return h.familyFromCtx(c)
	}
}

func registerGroupRoutes(g *gin.RouterGroup, h *Handler, scope string) {
	fid := routeFamilyID(h, scope)
	g.GET("/question-groups", func(c *gin.Context) { h.handleListGroups(c, fid(c)) })
	g.POST("/question-groups", func(c *gin.Context) { h.handleCreateGroup(c, fid(c)) })
	g.GET("/question-groups/:id", func(c *gin.Context) { h.handleGetGroup(c, fid(c)) })
	g.PUT("/question-groups/:id", func(c *gin.Context) { h.handleUpdateGroup(c, fid(c)) })
	g.DELETE("/question-groups/:id", func(c *gin.Context) { h.handleDeleteGroup(c, fid(c)) })
	g.POST("/question-groups/:id/items", func(c *gin.Context) { h.handleAddGroupItems(c, fid(c)) })
	g.DELETE("/question-groups/:id/items/:qid", func(c *gin.Context) { h.handleRemoveGroupItem(c, fid(c)) })
}

func registerAIRoutes(g *gin.RouterGroup, h *Handler, scope string) {
	fid := routeFamilyID(h, scope)
	g.GET("/ai/status", h.handleAIStatus)
	g.POST("/ai/generate", func(c *gin.Context) { h.handleAIGenerate(c, fid(c)) })
	g.POST("/ai/review", func(c *gin.Context) { h.handleAIReview(c, fid(c)) })
	g.GET("/ai/drafts", func(c *gin.Context) { h.handleAIDrafts(c, fid(c)) })
	g.POST("/ai/drafts/:id/approve", func(c *gin.Context) { h.handleAIApprove(c, fid(c)) })
	g.POST("/ai/drafts/:id/reject", func(c *gin.Context) { h.handleAIReject(c, fid(c)) })
}
