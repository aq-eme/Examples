//Дан массив целых чисел A и целое число k. Нужно найти и вывести индексы пары чисел, сумма которых равна k. Если таких чисел нет, то вернуть пустой слайс. Индексы можно вернуть в любом порядке.
//Given an array of integers A and an integer k. You need to find and output the indices of a pair of numbers whose sum is equal to k. If there are no such numbers, return an empty slice. The indices can be returned in any order.

package main

import (
	"fmt"
)

func main() {
	arr := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 0}
	k := 10

	result := find(arr, k)
	if result != nil {
		fmt.Printf("Индексы пары: %v\n", result)
		fmt.Printf("Значения пары: %v\n", []int{arr[result[0]], arr[result[1]]})
	} else {
		fmt.Println("Пара не найдена")
	}
}

func find(arr []int, k int) []int {
	m := make(map[int]int)
	for i, a := range arr {
		if j, ok := m[k-a]; ok {
			return []int{i, j} // возвращаем индексы найденной пары
		}
		m[a] = i // сохраняем значение → индекс
	}
	return nil // пара не найдена
}
