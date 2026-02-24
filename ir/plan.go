package ir

import (
	"fmt"
	"mini-sql-engine/ast"
	"strings"
)

type PlanNode interface {
	String(indent int) string
}

type ScanNode struct {
	Table string
}

func (n *ScanNode) String(indent int) string {
	return strings.Repeat("  ", indent) + fmt.Sprintf("-> ScanNode(Table: %s)\n", n.Table)
}

type SelectionNode struct {
	Condition ast.Expression
	Child     PlanNode
}

func (n *SelectionNode) String(indent int) string {
	str := strings.Repeat("  ", indent) + "-> SelectionNode\n"
	str += n.Child.String(indent + 1)
	return str
}

type ProjectionNode struct {
	Columns []string
	Child   PlanNode
}

func (n *ProjectionNode) String(indent int) string {
	str := strings.Repeat("  ", indent) + fmt.Sprintf("-> ProjectionNode(Columns: %v)\n", n.Columns)
	str += n.Child.String(indent + 1)
	return str
}

func BuildPlan(stmt *ast.SelectStatement) PlanNode {
	var current PlanNode

	current = &ScanNode{Table: stmt.Table}

	if stmt.Where != nil {
		current = &SelectionNode{
			Condition: stmt.Where,
			Child:     current,
		}
	}

	current = &ProjectionNode{
		Columns: stmt.Columns,
		Child:   current,
	}

	return current
}
