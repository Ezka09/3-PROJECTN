package main

import (
 "fmt"
)

const MaxEmployees = 512

type Employee struct {
 ID   int
 Name string
 Age  int
}

var employees [MaxEmployees]Employee
var count int = 0

// Добавление сотрудника
func addEmployee(id int, name string, age int) {
 if count >= MaxEmployees {
  fmt.Println("Достигнут лимит сотрудников!")
  return
 }

 employees[count] = Employee{
  ID:   id,
  Name: name,
  Age:  age,
 }

 count++
 fmt.Println("Сотрудник добавлен!")
}

// Удаление по ID
func deleteEmployee(id int) {
 for i := 0; i < count; i++ {
  if employees[i].ID == id {

   // Сдвиг элементов влево
   for j := i; j < count-1; j++ {
    employees[j] = employees[j+1]
   }

   count--
   fmt.Println("Сотрудник удалён!")
   return
  }
 }

 fmt.Println("Сотрудник не найден!")
}

// Показать всех сотрудников
func showEmployees() {
 if count == 0 {
  fmt.Println("Список пуст")
  return
 }

 for i := 0; i < count; i++ {
  fmt.Println("ID:", employees[i].ID,
   "Имя:", employees[i].Name,
   "Возраст:", employees[i].Age)
 }
}

func main() {

 addEmployee(1, "Ivan", 25)
 addEmployee(2, "Anna", 30)
 addEmployee(3, "Sergey", 28)

 fmt.Println("\nСписок сотрудников:")
 showEmployees()

 deleteEmployee(2)

 fmt.Println("\nПосле удаления:")
 showEmployees()
}