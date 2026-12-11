package main

import "fmt"

// Package-level constants
const ExamName = "NEET-UG 26"
const CandidateName = "S******a s****a"
const MaxMarks int = 720

func main() {
	// Function-level variables & constants
	const marksObtained int = 441
	const percentile float64 = 90.7561147
	const allIndiaRank int = 184612

	fmt.Println("Exam:", ExamName)
	fmt.Println("Candidate:", CandidateName)
	fmt.Printf("Marks: %d / %d\n", marksObtained, MaxMarks)
	fmt.Printf("Percentile: %.7f\n", percentile)
	fmt.Println("All India Rank (AIR):", allIndiaRank)
}
