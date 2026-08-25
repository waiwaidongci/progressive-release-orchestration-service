package release

import (
	"reflect"
	"testing"
)

func TestBatchPlanInputIsolation(t *testing.T) {
	input := make([]int, 3, 6); copy(input, []int{10, 50, 100})
	plan := NewBatchPlan(StrategyCanary, input); input[0] = 75
	if !reflect.DeepEqual(plan.Percentages, []int{10, 50, 100}) { t.Fatalf("plan changed with input: %v", plan.Percentages) }
}
func TestSortedResultIsolation(t *testing.T) {
	plan := BatchPlan{Percentages: []int{50, 10, 100}}; got := plan.Sorted(); got[0] = 99
	if !reflect.DeepEqual(plan.Percentages, []int{50, 10, 100}) { t.Fatalf("sorted result changed plan: %v", plan.Percentages) }
}
func TestCloneReleaseBatchIsolation(t *testing.T) {
	original := Release{BatchPercentages: []int{10, 50, 100}}; clone := CloneRelease(original); clone.BatchPercentages[1] = 75
	if !reflect.DeepEqual(original.BatchPercentages, []int{10, 50, 100}) { t.Fatalf("clone changed source: %v", original.BatchPercentages) }
}
func TestDocumentToBatchIsolation(t *testing.T) {
	original := Release{ID: "rel-1", ServiceID: "svc-1", VersionID: "ver-1", Environment: "staging", Strategy: StrategyCanary, Status: StatusDraft, BatchPercentages: []int{10, 50, 100}}
	doc := ToDocument(original); doc.BatchPercentages[0] = 25
	if original.BatchPercentages[0] != 10 { t.Fatalf("document changed source: %v", original.BatchPercentages) }
}
func TestDocumentFromBatchIsolation(t *testing.T) {
	doc := ReleaseDocument{ID: "rel-1", ServiceID: "svc-1", VersionID: "ver-1", Environment: "staging", Strategy: string(StrategyCanary), Status: string(StatusDraft), BatchPercentages: []int{10, 50, 100}}
	restored, err := FromDocument(doc); if err != nil { t.Fatal(err) }; restored.BatchPercentages[1] = 75
	if doc.BatchPercentages[1] != 50 { t.Fatalf("restored release changed document: %v", doc.BatchPercentages) }
}
