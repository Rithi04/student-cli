package output

import (
    "fmt"
    "github.com/Rithi04/student-cli/models"
)

func DisplayStudentResult(s models.Student) {
    fmt.Println("----- Student Result -----")
    fmt.Println("Name:", s.Name)
    fmt.Println("Marks:", s.Marks)
    fmt.Println("Total:", s.Total)
    fmt.Println("Grade:", s.Grade)
    fmt.Println("--------------------------")
}
