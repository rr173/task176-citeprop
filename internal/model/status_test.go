package model

import "testing"

func TestStatusMachine(t *testing.T) {
	if !modelDraft().CanRegister() {
		t.Error("draft 应可登记")
	}
	if modelRegistered().CanRegister() {
		t.Error("registered 不应再登记")
	}
	if !modelRegistered().CanCorrect() {
		t.Error("registered 应可更正")
	}
	if modelCorrected().CanCorrect() {
		t.Error("corrected 不应再更正")
	}
	if !modelCorrected().CanWithdraw() {
		t.Error("corrected 应可撤回")
	}
	if modelDraft().CanWithdraw() {
		t.Error("draft 不应可撤回")
	}
	if !modelRegistered().CanBeCited() {
		t.Error("registered 应可被引用")
	}
	if !modelCorrected().CanBeCited() {
		t.Error("corrected 应可被引用（更正后内容仍可被引用）")
	}
	if modelWithdrawn().CanBeCited() {
		t.Error("withdrawn 不应可被引用：来源文献已撤回")
	}
	if modelDraft().CanBeCited() {
		t.Error("draft 不应可被引用")
	}
}

func TestAssertionStatusMachine(t *testing.T) {
	if !modelActive().CanChallenge() {
		t.Error("active 应可被质疑")
	}
	if !modelChallenged().CanConfirm() {
		t.Error("challenged 应可确认")
	}
	if !modelPending().CanRevoke() {
		t.Error("pending_review 应可撤销")
	}
	if modelConfirmed().CanRevoke() {
		t.Error("confirmed 不应再撤销")
	}
}

func TestNormalizeLogicalID(t *testing.T) {
	got, err := NormalizeLogicalID("chem-1001", "CHEM")
	if err != nil || got != "CHEM-1001" {
		t.Errorf("NormalizeLogicalID = %q, %v", got, err)
	}
	if _, err := NormalizeLogicalID("BIO-1", "CHEM"); err == nil {
		t.Error("跨学科标识冲突应报错")
	}
	if _, err := NormalizeLogicalID("", "CHEM"); err == nil {
		t.Error("空逻辑标识应报错")
	}
}

func TestValidRelation(t *testing.T) {
	for _, r := range []Relation{RDirectSupport, RMethodDependency, RBackground, RMiscited} {
		if !ValidRelation(r) {
			t.Errorf("%s 应为合法关系", r)
		}
	}
	if ValidRelation("unknown") {
		t.Error("unknown 不应为合法关系")
	}
}

func TestImpactProofFingerprint(t *testing.T) {
	p1 := &ImpactProof{
		RootAssertion:   "C1@v1",
		TargetAssertion: "C2@v2",
		Level:           LPendingReview,
		Edges: []ProofEdge{
			{EdgeID: 1, Relation: "direct_support", From: "C1@v1", To: "C2@v2"},
		},
	}
	p2 := &ImpactProof{
		RootAssertion:   "C1@v1",
		TargetAssertion: "C2@v2",
		Level:           LPendingReview,
		Edges: []ProofEdge{
			{EdgeID: 1, Relation: "direct_support", From: "C1@v1", To: "C2@v2"},
		},
	}
	if p1.Fingerprint() != p2.Fingerprint() {
		t.Error("相同证明指纹应一致")
	}
	p2.Edges[0].EdgeID = 99
	if p1.Fingerprint() == p2.Fingerprint() {
		t.Error("不同边序列指纹应不同")
	}
}

// 测试辅助构造器。
func modelDraft() VStatus      { return VDraft }
func modelRegistered() VStatus { return VRegistered }
func modelCorrected() VStatus { return VCorrected }
func modelWithdrawn() VStatus  { return VWithdrawn }
func modelActive() AStatus     { return AActive }
func modelChallenged() AStatus { return AChallenged }
func modelPending() AStatus    { return APendingReview }
func modelConfirmed() AStatus  { return AConfirmed }
