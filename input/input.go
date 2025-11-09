package input

import (
    "bufio"
    "fmt"
    "os"
    "strconv"
    "strings"
)

func ReadStudentData() (string, []int) {
    reader := bufio.NewReader(os.Stdin)

    fmt.Print("Enter student name: ")
    name, _ := reader.ReadString('\n')
    name = strings.TrimSpace(name)

    fmt.Print("Enter marks separated by space: ")
    marksStr, _ := reader.ReadString('\n')
    marksStr = strings.TrimSpace(marksStr)
    marksSlice := strings.Split(marksStr, " ")

    marks := []int{}
    for _, m := range marksSlice {
        mark, _ := strconv.Atoi(m)
        marks = append(marks, mark)
    }

    return name, marks
}
