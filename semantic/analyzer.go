package semantic

import (
	"fmt"
	"mini-sql-engine/ast"
)

type Catalog struct {
	Tables map[string][]string
}

func NewCatalog() *Catalog {
	return &Catalog{
		Tables: map[string][]string{
			"mahasiswa": {"nim", "nama", "umur", "ipk", "jurusan"},
			"dosen":     {"nidn", "nama", "fakultas"},
		},
	}
}

func (c *Catalog) Validate(stmt *ast.SelectStatement) error {
	columns, exists := c.Tables[stmt.Table]
	if !exists {
		return fmt.Errorf("Table '%s' does not exist in catalog", stmt.Table)
	}

	for _, col := range stmt.Columns {
		if col == "*" {
			continue
		}
		if !contains(columns, col) {
			return fmt.Errorf("Column '%s' does not exist in table '%s'", col, stmt.Table)
		}
	}

	if stmt.Where != nil {
		err := c.validateExpression(stmt.Where, columns)
		if err != nil {
			return err
		}
	}

	return nil
}

func (c *Catalog) validateExpression(expr ast.Expression, validColumns []string) error {
	switch e := expr.(type) {
	case *ast.BinaryExpression:
		if err := c.validateExpression(e.Left, validColumns); err != nil {
			return err
		}
		if err := c.validateExpression(e.Right, validColumns); err != nil {
			return err
		}
	case *ast.ComparisonExpression:
		if !contains(validColumns, e.Column) {
			return fmt.Errorf("Column '%s' in WHERE clause does not exist", e.Column)
		}
	case *ast.UnaryExpression:
		return c.validateExpression(e.Expr, validColumns)
	}
	return nil
}

func contains(slice []string, val string) bool {
	for _, item := range slice {
		if item == val {
			return true
		}
	}
	return false
}
