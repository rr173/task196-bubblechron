package infer_test

import (
	"testing"

	"task196-bubblechron/internal/infer"
	"task196-bubblechron/internal/model"
)

func TestBug09_GapAgeIsPropagatedIntoDeepLayer(t *testing.T) {
	params := model.DefaultInferParams()
	solver := infer.NewSolver(params)
	result, err := solver.Solve(infer.SolverInput{
		ProfileID: "profile-gap",
		Slices: []infer.SliceInput{
			{Slice: &model.Slice{ID: "shallow", Seq: 1, TopDepthCM: 0, BottomDepthCM: 10, ThicknessCM: 10}},
			{Slice: &model.Slice{ID: "deep", Seq: 2, TopDepthCM: 20, BottomDepthCM: 30, ThicknessCM: 10}},
		},
		Anchors: nil,
		Params:  params,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Layers) != 2 || result.Layers[0].AgeMinKA < 8 || result.Layers[1].AgeMinKA < 50 {
		t.Fatalf("deep layer did not include the 10cm gap: %#v", result.Layers)
	}
}
