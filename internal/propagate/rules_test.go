package propagate

import (
	"testing"

	"task176-citeprop/internal/model"
)

func TestLevelFor(t *testing.T) {
	cases := []struct {
		rel  model.Relation
		want model.Level
	}{
		{model.RDirectSupport, model.LPendingReview},
		{model.RMethodDependency, model.LConfirmReproduction},
		{model.RBackground, model.LNotice},
	}
	for _, c := range cases {
		if got := LevelFor(c.rel); got != c.want {
			t.Errorf("LevelFor(%s) = %s, want %s", c.rel, got, c.want)
		}
	}
	if got := LevelFor(model.RMiscited); got != "" {
		t.Errorf("LevelFor(miscited) = %s, want empty", got)
	}
}

func TestMergeLevel(t *testing.T) {
	if got := MergeLevel(model.LNotice, model.LPendingReview); got != model.LPendingReview {
		t.Errorf("merge notice+review = %s, want review", got)
	}
	if got := MergeLevel(model.LConfirmReproduction, model.LNotice); got != model.LConfirmReproduction {
		t.Errorf("merge repro+notice = %s, want repro", got)
	}
	if got := MergeLevel(model.LNotice, model.LNotice); got != model.LNotice {
		t.Errorf("merge notice+notice = %s, want notice", got)
	}
}

func TestSeverityOrder(t *testing.T) {
	if Severity(model.LPendingReview) <= Severity(model.LConfirmReproduction) {
		t.Error("pending_review 必须比 confirm_reproduction 更严重")
	}
	if Severity(model.LConfirmReproduction) <= Severity(model.LNotice) {
		t.Error("confirm_reproduction 必须比 notice 更严重")
	}
}

func TestPruneProof(t *testing.T) {
	p := &model.ImpactProof{
		RootAssertion:   "C1@v1",
		TargetAssertion: "C9@v3",
		Level:           model.LPendingReview,
		Edges: []model.ProofEdge{
			{EdgeID: 1, Relation: "direct_support", From: "C1@v1", To: "C2@v2"},
			{EdgeID: 2, Relation: "background", From: "C2@v2", To: "C3@v2"},
			{EdgeID: 3, Relation: "direct_support", From: "C3@v2", To: "C9@v3"},
		},
	}
	pruned := PruneProof(p, DefaultPrune())
	if len(pruned.Edges) != 2 {
		t.Fatalf("裁剪后应剩 2 条边, got %d", len(pruned.Edges))
	}
	if !pruned.Pruned {
		t.Error("应标记 Pruned")
	}
	if pruned.Edges[1].Relation != "direct_support" {
		t.Errorf("背景边应被移除, got %s", pruned.Edges[1].Relation)
	}
}
