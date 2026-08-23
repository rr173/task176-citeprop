package store

import (
	"path/filepath"
	"testing"
	"time"

	"task176-citeprop/internal/model"
)

func TestPropagationCursorAndVisitedEdgesSurviveReopen(t *testing.T) {
	path := filepath.Join(t.TempDir(), "cursor.db")
	st, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	versionID, err := st.InsertVersion(&model.LiteratureVersion{
		LogicalID: "PHYS-9200", Fingerprint: "cursor-fp", Title: "cursor", Discipline: "PHYS",
		Status: model.VRegistered, VersionNo: 1, CreatedAt: now, UpdatedAt: now,
	})
	if err != nil {
		t.Fatal(err)
	}
	correctionID, err := st.InsertCorrection(&model.Correction{VersionID: versionID, Reason: "cursor test", Status: model.COpened, CreatedAt: now})
	if err != nil {
		t.Fatal(err)
	}
	runID, err := st.InsertRun(&model.PropagationRun{CorrectionID: correctionID, Status: model.RComputing, CreatedAt: now})
	if err != nil {
		t.Fatal(err)
	}
	visitedCount := 3
	if err := st.UpdateRunProgress(runID, model.RComputing, 8, visitedCount, nil); err != nil {
		t.Fatal(err)
	}
	if err := st.Close(); err != nil {
		t.Fatal(err)
	}

	reopened, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	incomplete, err := reopened.GetIncompleteRuns()
	if err != nil {
		t.Fatal(err)
	}
	if len(incomplete) != 1 || incomplete[0].CursorEdgeID != 8 || incomplete[0].VisitedEdges != visitedCount {
		t.Fatalf("recovered run=%+v", incomplete)
	}
}
