package utils

import "github.com/Rithi04/student-cli/models"

func CalculateTotal(marks []int) int {
    total := 0
    for _, mark := range marks {
        total += mark
    }
    return total
}

func CalculateGrade(total, subjects int) string {
    percent := float64(total) / float64(subjects*100) * 100
    switch {
    case percent >= 90:
        return "A"
    case percent >= 75:
        return "B"
    case percent >= 50:
        return "C"
    default:
        return "F"
    }
}

func ProcessStudent(s *models.Student) {
    s.Total = CalculateTotal(s.Marks)
    s.Grade = CalculateGrade(s.Total, len(s.Marks))
}
