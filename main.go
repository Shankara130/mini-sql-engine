package main

import (
	"fmt"
	"mini-sql-engine/ast"
	"mini-sql-engine/evaluator"
	"mini-sql-engine/ir"
	"mini-sql-engine/lexer"
	"mini-sql-engine/parser"
	"mini-sql-engine/semantic"
	"strings"
)

// Data Dummy Global
var DataMahasiswa = []map[string]string{
	{"nim": "1011", "nama": "Budi Santoso", "umur": "20", "ipk": "3.6", "jurusan": "Informatika"},
	{"nim": "1012", "nama": "Siti Aminah", "umur": "21", "ipk": "3.9", "jurusan": "Sistem Informasi"},
	{"nim": "1013", "nama": "Andi Wijaya", "umur": "19", "ipk": "3.4", "jurusan": "Informatika"},
	{"nim": "1014", "nama": "Rina Kumala", "umur": "22", "ipk": "3.8", "jurusan": "Teknik Komputer"},
	{"nim": "1015", "nama": "Joko Anwar", "umur": "20", "ipk": "2.9", "jurusan": "Sistem Informasi"},
}

var DataDosen = []map[string]string{
	{"nidn": "9001", "nama": "Prof. Hendra", "fakultas": "Informatika"},
	{"nidn": "9002", "nama": "Dr. Sari", "fakultas": "Informatika"},
	{"nidn": "9003", "nama": "Ir. Anton", "fakultas": "Teknik"},
}

func main() {
	// Daftar 5 Kasus Uji
	testCases := []struct {
		Nama  string
		Query string
	}{
		{"Kasus Uji 1: Query Normal (Valid)", "SELECT nim, nama FROM mahasiswa"},
		{"Kasus Uji 2: Query dengan Kondisi WHERE (Valid)", "SELECT * FROM dosen WHERE fakultas = 'Informatika'"},
		{"Kasus Uji 3: Error Semantik (Tabel tidak ada)", "SELECT nama FROM karyawan"},
		{"Kasus Uji 4: Error Semantik (Kolom tidak ada)", "SELECT nama, gaji FROM mahasiswa"},
		{"Kasus Uji 5: Error Sintaksis / Parser (Query tidak lengkap)", "SELECT nama FROM"},
	}

	for i, tc := range testCases {
		fmt.Printf("========== TEST CASE %d ==========\n", i+1)
		fmt.Printf("Skenario : %s\n", tc.Nama)
		fmt.Printf("Query    : %s\n\n", tc.Query)

		runEngine(tc.Query)

		fmt.Println(strings.Repeat("=", 34))
		fmt.Println()
	}
}

// Fungsi untuk mengeksekusi engine per query
func runEngine(input string) {
	// Mencegah program crash jika terjadi Syntax Error (Panic) dari Parser
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("❌ SYNTAX ERROR (PARSER FAILED):")
			fmt.Println(r)
		}
	}()

	// 1. Lexical Analysis
	l := lexer.New(input)
	tokens := l.Tokenize()
	fmt.Print("TOKENS: ")
	for _, t := range tokens {
		fmt.Printf("[%s:%s] ", t.Type, t.Value)
	}
	fmt.Println("\n")

	// 2. Syntax Analysis
	p := parser.New(tokens)
	stmt := p.ParseStatement()

	// 3. Semantic Analysis
	catalog := semantic.NewCatalog()
	err := catalog.Validate(stmt.(*ast.SelectStatement))
	if err != nil {
		fmt.Println("❌ SEMANTIC ERROR:")
		fmt.Println(err)
		return // Berhenti di sini jika semantik gagal
	}
	fmt.Println("✅ SEMANTIC ANALYSIS: PASS\n")

	// 4. Intermediate Representation
	plan := ir.BuildPlan(stmt.(*ast.SelectStatement))
	fmt.Println("--- EXECUTION PLAN ---")
	fmt.Print(plan.String(0))
	fmt.Println()

	// 5. Execution
	fmt.Println("--- EXECUTION RESULT ---")
	selectStmt := stmt.(*ast.SelectStatement)
	var targetData []map[string]string

	if selectStmt.Table == "mahasiswa" {
		targetData = DataMahasiswa
	} else if selectStmt.Table == "dosen" {
		targetData = DataDosen
	}

	selectedColumns := selectStmt.Columns
	if len(selectedColumns) == 1 && selectedColumns[0] == "*" {
		if selectStmt.Table == "mahasiswa" {
			selectedColumns = []string{"nim", "nama", "umur", "ipk", "jurusan"}
		} else {
			selectedColumns = []string{"nidn", "nama", "fakultas"}
		}
	}

	// Print Header
	for _, col := range selectedColumns {
		fmt.Printf("%-15s", col)
	}
	fmt.Println("\n---------------------------------------------------------")

	// Print Data
	matchCount := 0
	for _, row := range targetData {
		isMatch := true
		if selectStmt.Where != nil {
			isMatch = evaluator.Evaluate(selectStmt.Where, row)
		}

		if isMatch {
			matchCount++
			for _, col := range selectedColumns {
				fmt.Printf("%-15s", row[col])
			}
			fmt.Println()
		}
	}

	if matchCount == 0 {
		fmt.Println("(0 rows returned)")
	}
}
