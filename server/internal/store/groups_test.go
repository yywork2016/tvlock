package store

import (
	"encoding/json"
	"testing"
)

// 内置题库按「科目 + 章节」自动成组：重启后组 ID 与组内题目必须完全稳定，
// 否则家长配置的题组会在下次发版后悄悄失效。
func TestSeedBuiltinGroupsAreStableAndIdempotent(t *testing.T) {
	st := openTestStore(t)
	if err := st.SeedBuiltin(); err != nil {
		t.Fatalf("seed: %v", err)
	}

	groups, total, err := st.ListGroups("", GroupFilter{Grade: -1, Page: 1, PageSize: 100})
	if err != nil {
		t.Fatalf("list groups: %v", err)
	}
	if total == 0 || len(groups) == 0 {
		t.Fatal("builtin groups were not seeded")
	}
	if len(groups) != total {
		t.Fatalf("listed %d groups but total = %d", len(groups), total)
	}
	before := map[string]int{}
	for _, g := range groups {
		if g.Source != "builtin" || g.FamilyID != nil {
			t.Fatalf("group %s is not a global builtin group", g.ID)
		}
		if g.ItemCount == 0 {
			t.Fatalf("builtin group %s has no questions", g.ID)
		}
		if g.Grade != 8 || g.GroupSize <= 0 || g.PassRatio <= 0 {
			t.Fatalf("builtin group %s has invalid metadata: %+v", g.ID, g)
		}
		before[g.ID] = g.ItemCount
	}

	// 章节/知识点必须真正落库，不再像旧版那样只在 JSON 里存在。
	var withChapter int
	if err := st.DB.QueryRow(`SELECT COUNT(1) FROM questions WHERE source='builtin' AND chapter <> ''`).Scan(&withChapter); err != nil {
		t.Fatalf("count chapters: %v", err)
	}
	if withChapter == 0 {
		t.Fatal("chapter/topic were not persisted for builtin questions")
	}

	if err := st.SeedBuiltin(); err != nil {
		t.Fatalf("seed again: %v", err)
	}
	after, totalAfter, err := st.ListGroups("", GroupFilter{Grade: -1, Page: 1, PageSize: 100})
	if err != nil {
		t.Fatalf("list groups again: %v", err)
	}
	if totalAfter != total {
		t.Fatalf("group count changed across restarts: %d -> %d", total, totalAfter)
	}
	for _, g := range after {
		if before[g.ID] != g.ItemCount {
			t.Fatalf("group %s item count changed: %d -> %d", g.ID, before[g.ID], g.ItemCount)
		}
	}
}

func TestGroupCRUDAndFamilyVisibility(t *testing.T) {
	st := openTestStore(t)
	if err := st.SeedBuiltin(); err != nil {
		t.Fatalf("seed: %v", err)
	}
	q, err := st.CreateQuestion(QuestionInput{
		Subject: "math", Grade: 8, Type: "choice", Stem: "1+1=?",
		Options: []string{"1", "2", "3", "4"}, CorrectIndex: 1, Status: "active",
	})
	if err != nil {
		t.Fatalf("create question: %v", err)
	}

	familyA, familyB := "family-a", "family-b"
	g, err := st.CreateGroup(GroupInput{
		Name: "A 家专属题组", Subject: "math", Grade: 8, Chapter: "第一章",
		GroupSize: 3, PassRatio: 0.7, FamilyID: &familyA,
	})
	if err != nil {
		t.Fatalf("create group: %v", err)
	}
	if added, err := st.AddGroupItems(g.ID, []string{q.ID, q.ID, "does-not-exist"}); err != nil {
		t.Fatalf("add items: %v", err)
	} else if added != 1 {
		t.Fatalf("added = %d, want 1 (duplicate + missing should be skipped)", added)
	}

	// 家庭 B 看不到，也不应该能把 A 的题组挂到自己的设备配置上。
	if _, err := st.GroupByID(g.ID, familyB, false); err == nil {
		t.Fatal("family B should not see family A's group")
	}
	if st.GroupExistsForFamily(g.ID, familyB) {
		t.Fatal("GroupExistsForFamily leaked a private group")
	}
	if !st.GroupExistsForFamily(g.ID, familyA) {
		t.Fatal("GroupExistsForFamily rejected the owner")
	}

	items, err := st.GroupQuestions(g.ID, familyA, []string{"math"})
	if err != nil {
		t.Fatalf("group questions: %v", err)
	}
	if len(items) != 1 || items[0].ID != q.ID {
		t.Fatalf("group questions = %+v, want only %s", items, q.ID)
	}
	if none, err := st.GroupQuestions(g.ID, familyA, []string{"physics"}); err != nil {
		t.Fatalf("group questions filtered: %v", err)
	} else if len(none) != 0 {
		t.Fatalf("subject filter leaked %d questions", len(none))
	}

	detail, err := st.GroupByID(g.ID, familyA, true)
	if err != nil {
		t.Fatalf("group detail: %v", err)
	}
	if detail.ItemCount != 1 || len(detail.Items) != 1 {
		t.Fatalf("detail item count = %d/%d, want 1/1", detail.ItemCount, len(detail.Items))
	}

	updated, err := st.UpdateGroup(g.ID, familyA, GroupInput{
		Name: "改名后", Subject: "math", Grade: 8, Chapter: "第二章", GroupSize: 5, PassRatio: 0.8,
	})
	if err != nil {
		t.Fatalf("update group: %v", err)
	}
	if updated.Name != "改名后" || updated.GroupSize != 5 || updated.PassRatio != 0.8 {
		t.Fatalf("update not applied: %+v", updated)
	}
	if err := st.RemoveGroupItem(g.ID, q.ID); err != nil {
		t.Fatalf("remove item: %v", err)
	}
	if items, _ := st.GroupQuestions(g.ID, familyA, nil); len(items) != 0 {
		t.Fatal("removed item still served")
	}
	if err := st.SetGroupStatus(g.ID, familyA, "inactive"); err != nil {
		t.Fatalf("deactivate: %v", err)
	}
	if _, err := st.GroupByID(g.ID, familyA, false); err != nil {
		t.Fatalf("group should still be readable by id after deactivate: %v", err)
	}
	visible, _, err := st.ListGroups(familyA, GroupFilter{Grade: -1})
	if err != nil {
		t.Fatalf("list after deactivate: %v", err)
	}
	for _, item := range visible {
		if item.ID == g.ID {
			t.Fatal("inactive group still listed")
		}
	}
}

func TestApproveDraftIsAtomicAndSingleUse(t *testing.T) {
	st := openTestStore(t)
	if err := st.SeedBuiltin(); err != nil {
		t.Fatalf("seed: %v", err)
	}
	group, err := st.CreateGroup(GroupInput{
		Name: "AI 待审入组", Subject: "math", Grade: 8, GroupSize: 5, PassRatio: 0.6,
	})
	if err != nil {
		t.Fatalf("create group: %v", err)
	}
	payload := json.RawMessage(`{"subject":"math","grade":8,"type":"choice","stem":"2+2=?","options":["3","4","5","6"],"correct_index":1,"explanation":"2+2=4","difficulty":"easy"}`)
	drafts, err := st.CreateDrafts("batch-1", nil, []json.RawMessage{payload}, nil)
	if err != nil {
		t.Fatalf("create drafts: %v", err)
	}
	if len(drafts) != 1 || drafts[0].Status != "pending" {
		t.Fatalf("drafts = %+v", drafts)
	}

	q, err := st.ApproveDraft(drafts[0].ID, QuestionInput{
		Subject: "math", Grade: 8, Type: "choice", Stem: "2+2=?",
		Options: []string{"3", "4", "5", "6"}, CorrectIndex: 1,
		Explanation: "2+2=4", Difficulty: "easy", Status: "active",
		Chapter: "第一章", Topic: "加法",
	}, group.ID, nil)
	if err != nil {
		t.Fatalf("approve: %v", err)
	}
	if q.Source != "ai" || q.Chapter != "第一章" || q.Topic != "加法" {
		t.Fatalf("approved question = %+v", q)
	}
	items, err := st.GroupQuestions(group.ID, "", nil)
	if err != nil {
		t.Fatalf("group questions: %v", err)
	}
	if len(items) != 1 || items[0].ID != q.ID {
		t.Fatalf("approved question was not added to group: %+v", items)
	}
	d, err := st.DraftByID(drafts[0].ID, "")
	if err != nil {
		t.Fatalf("draft by id: %v", err)
	}
	if d.Status != "approved" || d.GroupID != group.ID {
		t.Fatalf("draft not marked approved: %+v", d)
	}
	// 重复审批必须失败，防止同一草稿刷出多道正式题。
	if _, err := st.ApproveDraft(drafts[0].ID, QuestionInput{}, group.ID, nil); err == nil {
		t.Fatal("approving the same draft twice should fail")
	}
	var count int
	_ = st.DB.QueryRow(`SELECT COUNT(1) FROM questions WHERE source = 'ai'`).Scan(&count)
	if count != 1 {
		t.Fatalf("source=ai question count = %d, want 1", count)
	}
}

func TestRejectDraftBlocksApproval(t *testing.T) {
	st := openTestStore(t)
	payload := json.RawMessage(`{"stem":"x"}`)
	drafts, err := st.CreateDrafts("batch-2", nil, []json.RawMessage{payload}, nil)
	if err != nil {
		t.Fatalf("create drafts: %v", err)
	}
	if err := st.UpdateDraftReview(drafts[0].ID, json.RawMessage(`{"verdict":"reject"}`)); err != nil {
		t.Fatalf("review: %v", err)
	}
	if err := st.RejectDraft(drafts[0].ID); err != nil {
		t.Fatalf("reject: %v", err)
	}
	if _, err := st.ApproveDraft(drafts[0].ID, QuestionInput{}, "", nil); err == nil {
		t.Fatal("rejected draft must not be approvable")
	}
}
