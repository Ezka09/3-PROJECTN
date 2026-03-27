package main

import (
 "fmt"
)

// Сортировка пузырьком
func bubbleSort(arr *[10]int) {
 n := len(arr)

 for i := 0; i < n-1; i++ {
  for j := 0; j < n-i-1; j++ {
   if arr[j] > arr[j+1] {
    // меняем местами
    arr[j], arr[j+1] = arr[j+1], arr[j]
   }
  }
 }
}

func main() {
 // статический массив
 arr := [10]int{9, 4, 7, 1, 3, 8, 2, 6, 5, 0}

 fmt.Println("До сортировки:", arr)

 bubbleSort(&arr)

 fmt.Println("После сортировки:", arr)
}