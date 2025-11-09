package main

import (
    "fmt"
    "github.com/Rithi04/student-cli/input"
    "github.com/Rithi04/student-cli/models"
    "github.com/Rithi04/student-cli/utils"
    "github.com/Rithi04/student-cli/output"
)

func main() {
    var students []models.Student
    var n int

    fmt.Print("Enter number of students: ")
    fmt.Scanln(&n)

    for i := 0; i < n; i++ {
        name, marks := input.ReadStudentData()
        student := models.Student{
            Name:  name,
            Marks: marks,
        }
        utils.ProcessStudent(&student)
        students = append(students, student)
    }

    fmt.Println("\n--- All Student Results ---")
    for _, s := range students {
        output.DisplayStudentResult(s)
    }
}
