package service

import (
	"path/filepath"
	"testing"

	"task176-citeprop/internal/model"
	"task176-citeprop/internal/store"
)

func TestPropagationImpactLevelsAndFrozenNotice(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "propagation.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	svc := New(st)

	rootVersion, err := svc.CreateVersion("CHEM-9100", "Root", "J.Root", "chemistry", "root-digest")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.RegisterVersion(rootVersion.ID); err != nil {
		t.Fatal(err)
	}
	targetVersion, err := svc.CreateVersion("BIO-9101", "Target", "J.Target", "biology", "target-digest")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.RegisterVersion(targetVersion.ID); err != nil {
		t.Fatal(err)
	}
	root, err := svc.AddAssertion(rootVersion.ID, "C1", "root claim")
	if err != nil {
		t.Fatal(err)
	}
	direct, err := svc.AddAssertion(targetVersion.ID, "C1", "direct claim")
	if err != nil {
		t.Fatal(err)
	}
	background, err := svc.AddAssertion(targetVersion.ID, "C2", "background claim")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.AddCitation(direct.ID, root.ID, model.RDirectSupport); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.AddCitation(background.ID, root.ID, model.RBackground); err != nil {
		t.Fatal(err)
	}

	result, err := svc.PublishCorrection(rootVersion.ID, "corrected measurement")
	if err != nil {
		t.Fatal(err)
	}
	if result.Run.ImpactCount != 2 || result.Notice.Status != model.NPendingConfirmation {
		t.Fatalf("propagation result=%+v notice=%+v", result.Run, result.Notice)
	}
	if _, err := svc.Notices.Publish(result.Notice.ID); err != nil {
		t.Fatal(err)
	}
	before, err := st.GetNotice(result.Notice.ID)
	if err != nil {
		t.Fatal(err)
	}

	// A later edge belongs to a future analysis and must not rewrite the
	// already published notice snapshot.
	followUp, err := svc.AddAssertion(targetVersion.ID, "C3", "method claim")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.AddCitation(followUp.ID, root.ID, model.RMethodDependency); err != nil {
		t.Fatal(err)
	}
	after, err := st.GetNotice(result.Notice.ID)
	if err != nil {
		t.Fatal(err)
	}
	if before.SnapshotJSON != after.SnapshotJSON || after.Status != model.NPublished {
		t.Fatalf("published notice changed: before=%s after=%s status=%s", before.SnapshotJSON, after.SnapshotJSON, after.Status)
	}
}
