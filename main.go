package main

import (
	"fmt"
	"math/rand"
	"strings"
	"time"
	
	// Для constraints.Ordered (нужен go get)
	"golang.org/x/exp/constraints"
)

// ============================================================================
// 1. ПАКЕТ: list (односвязный и двусвязный списки)
// ============================================================================

// NodeS - узел односвязного списка (Singly)
type NodeS[T any] struct {
	Value T
	Next  *NodeS[T]
}

// SinglyLinkedList - односвязный список с дженериками
type SinglyLinkedList[T any] struct {
	head *NodeS[T]
	size int
}

func NewSinglyLinkedList[T any]() *SinglyLinkedList[T] {
	return &SinglyLinkedList[T]{head: nil, size: 0}
}

func (l *SinglyLinkedList[T]) Add(value T) {
	node := &NodeS[T]{Value: value, Next: nil}
	if l.head == nil {
		l.head = node
	} else {
		current := l.head
		for current.Next != nil {
			current = current.Next
		}
		current.Next = node
	}
	l.size++
}

func (l *SinglyLinkedList[T]) Remove(index int) error {
	if index < 0 || index >= l.size {
		return fmt.Errorf("индекс %d вне диапазона [0, %d]", index, l.size-1)
	}
	if index == 0 {
		l.head = l.head.Next
	} else {
		current := l.head
		for i := 0; i < index-1; i++ {
			current = current.Next
		}
		current.Next = current.Next.Next
	}
	l.size--
	return nil
}

func (l *SinglyLinkedList[T]) Get(index int) (T, error) {
	var zero T
	if index < 0 || index >= l.size {
		return zero, fmt.Errorf("индекс %d вне диапазона [0, %d]", index, l.size-1)
	}
	current := l.head
	for i := 0; i < index; i++ {
		current = current.Next
	}
	return current.Value, nil
}

func (l *SinglyLinkedList[T]) Size() int {
	return l.size
}

func (l *SinglyLinkedList[T]) Print() {
	current := l.head
	for current != nil {
		fmt.Printf("%v ", current.Value)
		current = current.Next
	}
	fmt.Println()
}

// NodeD - узел двусвязного списка (Doubly)
type NodeD[T any] struct {
	Value T
	Prev  *NodeD[T]
	Next  *NodeD[T]
}

// DoublyLinkedList - двусвязный список с дженериками
type DoublyLinkedList[T any] struct {
	head *NodeD[T]
	tail *NodeD[T]
	size int
}

func NewDoublyLinkedList[T any]() *DoublyLinkedList[T] {
	return &DoublyLinkedList[T]{head: nil, tail: nil, size: 0}
}

func (l *DoublyLinkedList[T]) Add(value T) {
	node := &NodeD[T]{Value: value, Prev: l.tail, Next: nil}
	if l.head == nil {
		l.head = node
		l.tail = node
	} else {
		l.tail.Next = node
		l.tail = node
	}
	l.size++
}

func (l *DoublyLinkedList[T]) AddFirst(value T) {
	node := &NodeD[T]{Value: value, Prev: nil, Next: l.head}
	if l.head == nil {
		l.head = node
		l.tail = node
	} else {
		l.head.Prev = node
		l.head = node
	}
	l.size++
}

func (l *DoublyLinkedList[T]) Remove(index int) error {
	if index < 0 || index >= l.size {
		return fmt.Errorf("индекс %d вне диапазона [0, %d]", index, l.size-1)
	}
	var current *NodeD[T]
	if index < l.size/2 {
		current = l.head
		for i := 0; i < index; i++ {
			current = current.Next
		}
	} else {
		current = l.tail
		for i := l.size - 1; i > index; i-- {
			current = current.Prev
		}
	}
	if current.Prev != nil {
		current.Prev.Next = current.Next
	} else {
		l.head = current.Next
	}
	if current.Next != nil {
		current.Next.Prev = current.Prev
	} else {
		l.tail = current.Prev
	}
	l.size--
	return nil
}

func (l *DoublyLinkedList[T]) Get(index int) (T, error) {
	var zero T
	if index < 0 || index >= l.size {
		return zero, fmt.Errorf("индекс %d вне диапазона [0, %d]", index, l.size-1)
	}
	var current *NodeD[T]
	if index < l.size/2 {
		current = l.head
		for i := 0; i < index; i++ {
			current = current.Next
		}
	} else {
		current = l.tail
		for i := l.size - 1; i > index; i-- {
			current = current.Prev
		}
	}
	return current.Value, nil
}

func (l *DoublyLinkedList[T]) Size() int {
	return l.size
}

func (l *DoublyLinkedList[T]) PrintForward() {
	current := l.head
	for current != nil {
		fmt.Printf("%v ", current.Value)
		current = current.Next
	}
	fmt.Println()
}

func (l *DoublyLinkedList[T]) PrintBackward() {
	current := l.tail
	for current != nil {
		fmt.Printf("%v ", current.Value)
		current = current.Prev
	}
	fmt.Println()
}

// ============================================================================
// 2. ПАКЕТ: tree (бинарное дерево)
// ============================================================================

// TreeNode - узел бинарного дерева
type TreeNode[T constraints.Ordered] struct {
	Value T
	Left  *TreeNode[T]
	Right *TreeNode[T]
}

// BinaryTree - бинарное дерево поиска с дженериками
type BinaryTree[T constraints.Ordered] struct {
	root *TreeNode[T]
	size int
}

func NewBinaryTree[T constraints.Ordered]() *BinaryTree[T] {
	return &BinaryTree[T]{root: nil, size: 0}
}

func (t *BinaryTree[T]) Insert(value T) {
	node := &TreeNode[T]{Value: value, Left: nil, Right: nil}
	if t.root == nil {
		t.root = node
		t.size++
		return
	}
	current := t.root
	for {
		if value < current.Value {
			if current.Left == nil {
				current.Left = node
				t.size++
				return
			}
			current = current.Left
		} else if value > current.Value {
			if current.Right == nil {
				current.Right = node
				t.size++
				return
			}
			current = current.Right
		} else {
			return
		}
	}
}

func (t *BinaryTree[T]) Contains(value T) bool {
	current := t.root
	for current != nil {
		if value == current.Value {
			return true
		} else if value < current.Value {
			current = current.Left
		} else {
			current = current.Right
		}
	}
	return false
}

func (t *BinaryTree[T]) Size() int {
	return t.size
}

func (t *BinaryTree[T]) InOrder() []T {
	result := make([]T, 0, t.size)
	t.inOrderTraverse(t.root, &result)
	return result
}

func (t *BinaryTree[T]) inOrderTraverse(node *TreeNode[T], result *[]T) {
	if node == nil {
		return
	}
	t.inOrderTraverse(node.Left, result)
	*result = append(*result, node.Value)
	t.inOrderTraverse(node.Right, result)
}

func (t *BinaryTree[T]) Min() (T, error) {
	var zero T
	if t.root == nil {
		return zero, fmt.Errorf("дерево пусто")
	}
	current := t.root
	for current.Left != nil {
		current = current.Left
	}
	return current.Value, nil
}

func (t *BinaryTree[T]) Max() (T, error) {
	var zero T
	if t.root == nil {
		return zero, fmt.Errorf("дерево пусто")
	}
	current := t.root
	for current.Right != nil {
		current = current.Right
	}
	return current.Value, nil
}

// ============================================================================
// 3. ПАКЕТ: converter (конвертер римских чисел)
// ============================================================================

func RomanToArabic(roman string) (int, error) {
	romanMap := map[byte]int{
		'I': 1, 'V': 5, 'X': 10, 'L': 50,
		'C': 100, 'D': 500, 'M': 1000,
	}
	roman = strings.ToUpper(roman)
	result := 0
	prevValue := 0
	for i := len(roman) - 1; i >= 0; i-- {
		currentValue, exists := romanMap[roman[i]]
		if !exists {
			return 0, fmt.Errorf("недопустимый символ: %c", roman[i])
		}
		if currentValue < prevValue {
			result -= currentValue
		} else {
			result += currentValue
		}
		prevValue = currentValue
	}
	return result, nil
}

func ArabicToRoman(num int) (string, error) {
	if num <= 0 || num > 3999 {
		return "", fmt.Errorf("число должно быть в диапазоне 1-3999")
	}
	values := []int{1000, 900, 500, 400, 100, 90, 50, 40, 10, 9, 5, 4, 1}
	symbols := []string{"M", "CM", "D", "CD", "C", "XC", "L", "XL", "X", "IX", "V", "IV", "I"}
	result := ""
	for i := 0; i < len(values); i++ {
		for num >= values[i] {
			num -= values[i]
			result += symbols[i]
		}
	}
	return result, nil
}

// ============================================================================
// 4. ПАКЕТ: matrix (матрица с уникальными числами)
// ============================================================================

type UniqueMatrix struct {
	data [][]int
	rows int
	cols int
}

func NewUniqueMatrix(rows, cols, min, max int) (*UniqueMatrix, error) {
	if rows <= 0 || cols <= 0 {
		return nil, fmt.Errorf("размеры матрицы должны быть положительными")
	}
	totalCells := rows * cols
	if max-min+1 < totalCells {
		return nil, fmt.Errorf("диапазон [%d, %d] слишком мал для %d уникальных чисел",
			min, max, totalCells)
	}
	rand.Seed(time.Now().UnixNano())
	matrix := make([][]int, rows)
	for i := range matrix {
		matrix[i] = make([]int, cols)
	}
	used := make(map[int]bool)
	for i := 0; i < rows; i++ {
		for j := 0; j < cols; j++ {
			for {
				num := rand.Intn(max-min+1) + min
				if !used[num] {
					matrix[i][j] = num
					used[num] = true
					break
				}
			}
		}
	}
	return &UniqueMatrix{
		data: matrix,
		rows: rows,
		cols: cols,
	}, nil
}

func (m *UniqueMatrix) Get(row, col int) (int, error) {
	if row < 0 || row >= m.rows || col < 0 || col >= m.cols {
		return 0, fmt.Errorf("индексы [%d,%d] вне диапазона [0,%d]x[0,%d]",
			row, col, m.rows-1, m.cols-1)
	}
	return m.data[row][col], nil
}

func (m *UniqueMatrix) Set(row, col, value int) error {
	if row < 0 || row >= m.rows || col < 0 || col >= m.cols {
		return fmt.Errorf("индексы [%d,%d] вне диапазона [0,%d]x[0,%d]",
			row, col, m.rows-1, m.cols-1)
	}
	for i := 0; i < m.rows; i++ {
		for j := 0; j < m.cols; j++ {
			if m.data[i][j] == value && (i != row || j != col) {
				return fmt.Errorf("значение %d уже существует в матрице", value)
			}
		}
	}
	m.data[row][col] = value
	return nil
}

func (m *UniqueMatrix) Rows() int {
	return m.rows
}

func (m *UniqueMatrix) Cols() int {
	return m.cols
}

func (m *UniqueMatrix) Print() {
	for i := 0; i < m.rows; i++ {
		for j := 0; j < m.cols; j++ {
			fmt.Printf("%4d ", m.data[i][j])
		}
		fmt.Println()
	}
}

func (m *UniqueMatrix) IsUnique() bool {
	seen := make(map[int]bool)
	for i := 0; i < m.rows; i++ {
		for j := 0; j < m.cols; j++ {
			if seen[m.data[i][j]] {
				return false
			}
			seen[m.data[i][j]] = true
		}
	}
	return true
}

// ============================================================================
// MAIN функция - демонстрация работы всего кода
// ============================================================================

func main() {
	fmt.Println("==========================================")
	fmt.Println("  ДЕМОНСТРАЦИЯ РАБОТЫ С ДЖЕНЕРИКАМИ")
	fmt.Println("==========================================\n")

	// 1. Демонстрация односвязного списка
	fmt.Println("1. ОДНОСВЯЗНЫЙ СПИСОК (int):")
	intList := NewSinglyLinkedList[int]()
	intList.Add(10)
	intList.Add(20)
	intList.Add(30)
	intList.Add(40)
	fmt.Print("  Элементы: ")
	intList.Print()
	val, _ := intList.Get(2)
	fmt.Printf("  Элемент [2]: %d\n", val)
	intList.Remove(1)
	fmt.Print("  После удаления [1]: ")
	intList.Print()
	fmt.Printf("  Размер: %d\n\n", intList.Size())

	// 2. Демонстрация двусвязного списка
	fmt.Println("2. ДВУСВЯЗНЫЙ СПИСОК (string):")
	strList := NewDoublyLinkedList[string]()
	strList.Add("один")
	strList.Add("два")
	strList.Add("три")
	strList.AddFirst("ноль")
	fmt.Print("  Прямой обход: ")
	strList.PrintForward()
	fmt.Print("  Обратный обход: ")
	strList.PrintBackward()
	fmt.Printf("  Размер: %d\n\n", strList.Size())

	// 3. Демонстрация бинарного дерева
	fmt.Println("3. БИНАРНОЕ ДЕРЕВО (int):")
	tree := NewBinaryTree[int]()
	values := []int{50, 30, 70, 20, 40, 60, 80}
	for _, v := range values {
		tree.Insert(v)
	}
	fmt.Printf("  Размер: %d\n", tree.Size())
	fmt.Printf("  Содержит 40: %v\n", tree.Contains(40))
	fmt.Printf("  Содержит 100: %v\n", tree.Contains(100))
	min, _ := tree.Min()
	max, _ := tree.Max()
	fmt.Printf("  Min: %d, Max: %d\n", min, max)
	fmt.Printf("  In-order (отсортировано): %v\n\n", tree.InOrder())

	// 4. Демонстрация бинарного дерева со строками
	fmt.Println("   БИНАРНОЕ ДЕРЕВО (string):")
	strTree := NewBinaryTree[string]()
	words := []string{"banana", "apple", "cherry", "date"}
	for _, w := range words {
		strTree.Insert(w)
	}
	fmt.Printf("  Отсортированные строки: %v\n\n", strTree.InOrder())

	// 5. Демонстрация конвертера
	fmt.Println("4. КОНВЕРТЕР РИМСКИХ ЧИСЕЛ:")
	romans := []string{"III", "IV", "IX", "LVIII", "MCMXC", "MMXXIV"}
	for _, r := range romans {
		arabic, _ := RomanToArabic(r)
		fmt.Printf("  %s = %d\n", r, arabic)
	}
	
	fmt.Println("\n   ОБРАТНАЯ КОНВЕРТАЦИЯ:")
	arabics := []int{3, 4, 9, 58, 1990, 2024}
	for _, a := range arabics {
		roman, _ := ArabicToRoman(a)
		fmt.Printf("  %d = %s\n", a, roman)
	}
	fmt.Println()

	// 6. Демонстрация матрицы
	fmt.Println("5. МАТРИЦА С УНИКАЛЬНЫМИ ЧИСЛАМИ:")
	matrix, _ := NewUniqueMatrix(4, 4, 1, 20)
	matrix.Print()
	fmt.Printf("  Все числа уникальны: %v\n", matrix.IsUnique())
	val2, _ := matrix.Get(0, 1)
	fmt.Printf("  Значение [0,1]: %d\n", val2)
	err := matrix.Set(0, 0, val2)
	if err != nil {
		fmt.Printf("  Попытка дубликата: %v\n", err)
	}
}