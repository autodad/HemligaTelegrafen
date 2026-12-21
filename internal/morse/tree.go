package morse

// TreeNode är en nod i avkodningsträdet. Vänster gren (Left) motsvarar en
// prick "." och höger gren (Right) ett streck "-". ID:t är nodens hela
// morsesevens (roten har tomt ID), så frontend och backend pekar på exakt
// samma noder.
type TreeNode struct {
	ID    string    `json:"id"`
	Char  string    `json:"char,omitempty"` // tom för noder som inte är bokstäver
	Code  string    `json:"code,omitempty"`
	Left  *TreeNode `json:"left,omitempty"`
	Right *TreeNode `json:"right,omitempty"`
}

// BuildTree bygger det binära trädet från alfabetet. Koden är prefixfri,
// varje väg från roten slutar på högst en bokstav.
func BuildTree(letters []Letter) *TreeNode {
	root := &TreeNode{ID: ""}
	for _, l := range letters {
		node := root
		for _, sym := range l.Code {
			edge := &node.Right
			if sym == '.' {
				edge = &node.Left
			}
			if *edge == nil {
				*edge = &TreeNode{ID: node.ID + string(sym)}
			}
			node = *edge
		}
		node.Char = l.Char
		node.Code = l.Code
	}
	return root
}
