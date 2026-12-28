package daemon

import (
	"testing"

	"vector-foundry-144/internal/model"
)

// leaf builds a pane node holding a window with the given id.
func leaf(id string) *model.PaneNode {
	return &model.PaneNode{Leaf: &model.Window{ID: id}}
}

// split builds a split pane node with the given axis, ratio and children.
func split(horizontal bool, ratio float64, a, b *model.PaneNode) *model.PaneNode {
	return &model.PaneNode{Split: &model.SplitNode{
		Horizontal: horizontal,
		Ratio:      ratio,
		Children:   [2]*model.PaneNode{a, b},
	}}
}

func TestSplitRatioDefaultsAndClamps(t *testing.T) {
	if got := splitRatio(0); got != 0.5 {
		t.Fatalf("splitRatio(0) = %v, want 0.5", got)
	}
	if got := splitRatio(-1); got != 0.5 {
		t.Fatalf("splitRatio(-1) = %v, want 0.5", got)
	}
	if got := splitRatio(0.42); got != 0.42 {
		t.Fatalf("splitRatio(0.42) = %v, want 0.42", got)
	}
	if got := splitRatio(0.99); got != 0.9 {
		t.Fatalf("splitRatio(0.99) = %v, want 0.9", got)
	}
	if got := splitRatio(0.01); got != 0.1 {
		t.Fatalf("splitRatio(0.01) = %v, want 0.1", got)
	}
}

func TestSplitRatioBoundaryValues(t *testing.T) {
	// Exact boundary values should be preserved (they're within [0.1, 0.9])
	if got := splitRatio(0.1); got != 0.1 {
		t.Fatalf("splitRatio(0.1) = %v, want 0.1", got)
	}
	if got := splitRatio(0.9); got != 0.9 {
		t.Fatalf("splitRatio(0.9) = %v, want 0.9", got)
	}

	// Values just inside boundaries should be preserved
	if got := splitRatio(0.1001); got != 0.1001 {
		t.Fatalf("splitRatio(0.1001) = %v, want 0.1001", got)
	}
	if got := splitRatio(0.8999); got != 0.8999 {
		t.Fatalf("splitRatio(0.8999) = %v, want 0.8999", got)
	}
	// 0.9001 is just above 0.9, should be clamped to 0.9
	if got := splitRatio(0.9001); got != 0.9 {
		t.Fatalf("splitRatio(0.9001) = %v, want 0.9", got)
	}
	// 0.0998 is just below 0.1, should be clamped to 0.1
	if got := splitRatio(0.0998); got != 0.1 {
		t.Fatalf("splitRatio(0.0998) = %v, want 0.1", got)
	}
	// 0.9002 is above 0.9, should be clamped to 0.9
	if got := splitRatio(0.9002); got != 0.9 {
		t.Fatalf("splitRatio(0.9002) = %v, want 0.9", got)
	}

	// Extreme values should be clamped
	if got := splitRatio(1.0); got != 0.9 {
		t.Fatalf("splitRatio(1.0) = %v, want 0.9", got)
	}
	if got := splitRatio(2.0); got != 0.9 {
		t.Fatalf("splitRatio(2.0) = %v, want 0.9", got)
	}
	// Negative values <= 0 go to 0.5 default
	if got := splitRatio(-0.5); got != 0.5 {
		t.Fatalf("splitRatio(-0.5) = %v, want 0.5", got)
	}
	if got := splitRatio(-10.0); got != 0.5 {
		t.Fatalf("splitRatio(-10.0) = %v, want 0.5", got)
	}
}

func TestSplitPaneNodeUsesUsableRatio(t *testing.T) {
	d := &Daemon{}
	root := leaf("window-1")
	got := d.splitPaneNode(root, "window-1", &model.Window{ID: "window-2"}, true, 0)

	if got.Split == nil {
		t.Fatal("expected a split node")
	}
	if !got.Split.Horizontal {
		t.Fatal("expected horizontal split")
	}
	if got.Split.Ratio != 0.5 {
		t.Fatalf("ratio = %v, want 0.5 for an unset ratio", got.Split.Ratio)
	}
	if !paneContains(got, "window-1") || !paneContains(got, "window-2") {
		t.Fatal("split must contain both panes")
	}
}

func TestSplitPaneNodeUsesUsableRatioCustom(t *testing.T) {
	d := &Daemon{}
	root := leaf("window-1")
	got := d.splitPaneNode(root, "window-1", &model.Window{ID: "window-2"}, true, 0.42)

	if got.Split == nil {
		t.Fatal("expected a split node")
	}
	if got.Split.Ratio != 0.42 {
		t.Fatalf("ratio = %v, want 0.42", got.Split.Ratio)
	}
	if !paneContains(got, "window-1") || !paneContains(got, "window-2") {
		t.Fatal("split must contain both panes")
	}
}

func TestSplitPaneNodeUsesUsableRatioClamp(t *testing.T) {
	d := &Daemon{}
	root := leaf("window-1")
	got := d.splitPaneNode(root, "window-1", &model.Window{ID: "window-2"}, true, 0.99)

	if got.Split.Ratio != 0.9 {
		t.Fatalf("ratio = %v, want clamped 0.9", got.Split.Ratio)
	}
	if !paneContains(got, "window-1") || !paneContains(got, "window-2") {
		t.Fatal("split must contain both panes")
	}
}

func TestSplitPaneNodeUsableRatioNegative(t *testing.T) {
	d := &Daemon{}
	root := leaf("window-1")
	got := d.splitPaneNode(root, "window-1", &model.Window{ID: "window-2"}, true, -1)

	if got.Split.Ratio != 0.5 {
		t.Fatalf("ratio = %v, want 0.5 for negative ratio", got.Split.Ratio)
	}
	if !paneContains(got, "window-1") || !paneContains(got, "window-2") {
		t.Fatal("split must contain both panes")
	}
}

func TestSplitPaneNodeUsableRatioExtreme(t *testing.T) {
	d := &Daemon{}
	root := leaf("window-1")
	got := d.splitPaneNode(root, "window-1", &model.Window{ID: "window-2"}, true, 100.0)

	if got.Split.Ratio != 0.9 {
		t.Fatalf("ratio = %v, want clamped 0.9 for extreme ratio", got.Split.Ratio)
	}
	if !paneContains(got, "window-1") || !paneContains(got, "window-2") {
		t.Fatal("split must contain both panes")
	}
}

func TestSplitPaneNodeUsableRatioZero(t *testing.T) {
	d := &Daemon{}
	root := leaf("window-1")
	got := d.splitPaneNode(root, "window-1", &model.Window{ID: "window-2"}, true, 0)

	if got.Split.Ratio != 0.5 {
		t.Fatalf("ratio = %v, want 0.5 for zero ratio", got.Split.Ratio)
	}
	if !paneContains(got, "window-1") || !paneContains(got, "window-2") {
		t.Fatal("split must contain both panes")
	}
}

func TestResizePaneOnlyTouchesMatchingAxis(t *testing.T) {
	d := &Daemon{}
	// root: horizontal split [ A, vertical split [ B, C ] ]
	root := split(true, 0.5,
		leaf("A"),
		split(false, 0.5, leaf("B"), leaf("C")),
	)

	// "h" names the horizontal split axis: it resizes the outer split that
	// holds B, and leaves the inner vertical split alone.
	got := d.resizePaneNode(root, "B", 10, "h")
	if got.Split.Ratio != 0.6 {
		t.Fatalf("outer ratio = %v, want 0.6", got.Split.Ratio)
	}
	if inner := got.Split.Children[1]; inner.Split.Ratio != 0.5 {
		t.Fatalf("inner ratio = %v, want unchanged 0.5", inner.Split.Ratio)
	}

	// "v" names the vertical split axis: it resizes the inner split that
	// holds B, and leaves the outer horizontal split alone.
	got = d.resizePaneNode(root, "B", 10, "v")
	if inner := got.Split.Children[1]; inner.Split.Ratio != 0.6 {
		t.Fatalf("inner ratio = %v, want 0.6", inner.Split.Ratio)
	}
	if got.Split.Ratio != 0.6 {
		t.Fatalf("outer ratio = %v, want unchanged 0.6", got.Split.Ratio)
	}
}

func TestResizePaneClampsRatio(t *testing.T) {
	d := &Daemon{}
	root := split(true, 0.5, leaf("A"), leaf("B"))

	d.resizePaneNode(root, "A", 500, "h")
	if root.Split.Ratio != 0.9 {
		t.Fatalf("ratio = %v, want clamped 0.9", root.Split.Ratio)
	}

	d.resizePaneNode(root, "A", -500, "h")
	if root.Split.Ratio != 0.1 {
		t.Fatalf("ratio = %v, want clamped 0.1", root.Split.Ratio)
	}
}

func TestPaneTreeNodeCarriesFocusAndSplits(t *testing.T) {
	root := split(true, 0.4, leaf("A"), leaf("B"))
	node := paneTreeNode(root, &model.Window{ID: "B"})

	if node.Split == nil || !node.Split.Horizontal || node.Split.Ratio != 0.4 {
		t.Fatalf("unexpected split node: %+v", node)
	}
	if node.Split.Children[0].Focused {
		t.Fatal("A must not be focused")
	}
	if !node.Split.Children[1].Focused {
		t.Fatal("B must be focused")
	}
	if node.Split.Children[1].WindowID != "B" {
		t.Fatalf("window id = %q, want B", node.Split.Children[1].WindowID)
	}
}

func TestSplitPaneNodeNestedPreservesOuterAndLinksParent(t *testing.T) {
	d := &Daemon{}
	// root: horizontal split [ A, B ] at ratio 0.3
	root := split(true, 0.3, leaf("A"), leaf("B"))
	root.Split.Children[0].Parent = root
	root.Split.Children[1].Parent = root

	// Split B vertically; the outer horizontal split and its ratio must survive.
	got := d.splitPaneNode(root, "B", &model.Window{ID: "C"}, false, 0.5)

	if got != root {
		t.Fatal("nested split must reuse the existing root, not rebuild it")
	}
	if !got.Split.Horizontal || got.Split.Ratio != 0.3 {
		t.Fatalf("outer split changed: horizontal=%v ratio=%v", got.Split.Horizontal, got.Split.Ratio)
	}
	inner := got.Split.Children[1]
	if inner.Split == nil || inner.Split.Horizontal {
		t.Fatalf("B must become a vertical split, got %+v", inner.Split)
	}
	if inner.Split.Ratio != 0.5 {
		t.Fatalf("inner ratio = %v, want 0.5", inner.Split.Ratio)
	}
	if inner.Parent != root {
		t.Fatal("inner split's Parent must point at the outer split")
	}
	if inner.Split.Children[0].Parent != inner || inner.Split.Children[1].Parent != inner {
		t.Fatal("new leaves must point their Parent at the inner split")
	}
	if !paneContains(got, "A") || !paneContains(got, "B") || !paneContains(got, "C") {
		t.Fatal("tree must contain A, B and C")
	}
}

func TestSplitRatioBoundaryExact(t *testing.T) {
	if got := splitRatio(0.1); got != 0.1 {
		t.Fatalf("splitRatio(0.1) = %v, want 0.1", got)
	}
	if got := splitRatio(0.9); got != 0.9 {
		t.Fatalf("splitRatio(0.9) = %v, want 0.9", got)
	}
	if got := splitRatio(0.1000001); got != 0.1000001 {
		t.Fatalf("splitRatio(0.1000001) = %v, want 0.1000001", got)
	}
	if got := splitRatio(0.8999999); got != 0.8999999 {
		t.Fatalf("splitRatio(0.8999999) = %v, want 0.8999999", got)
	}
}

func TestSplitPaneNodeVerticalSplit(t *testing.T) {
	d := &Daemon{}
	root := leaf("window-1")
	got := d.splitPaneNode(root, "window-1", &model.Window{ID: "window-2"}, false, 0.42)

	if got.Split == nil {
		t.Fatal("expected a split node")
	}
	if got.Split.Horizontal {
		t.Fatal("expected vertical split, got horizontal")
	}
	if got.Split.Ratio != 0.42 {
		t.Fatalf("ratio = %v, want 0.42", got.Split.Ratio)
	}
	if !paneContains(got, "window-1") || !paneContains(got, "window-2") {
		t.Fatal("split must contain both panes")
	}
}

func TestSplitPaneNodeVerticalSplitDefaultRatio(t *testing.T) {
	d := &Daemon{}
	root := leaf("window-1")
	got := d.splitPaneNode(root, "window-1", &model.Window{ID: "window-2"}, false, 0)

	if got.Split == nil {
		t.Fatal("expected a split node")
	}
	if got.Split.Horizontal {
		t.Fatal("expected vertical split, got horizontal")
	}
	if got.Split.Ratio != 0.5 {
		t.Fatalf("ratio = %v, want 0.5 for unset vertical ratio", got.Split.Ratio)
	}
	if !paneContains(got, "window-1") || !paneContains(got, "window-2") {
		t.Fatal("split must contain both panes")
	}
}
