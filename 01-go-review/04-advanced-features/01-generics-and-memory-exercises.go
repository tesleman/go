package main

import (
	"fmt"
	"sync"
	"sync/atomic"
	"unsafe"
)

// ============================================================================
// ГЕНЕРИКИ — вправи з перевіркою
// ============================================================================

// Завдання 1: Generic Stack
// Реалізуйте стек, що працює з будь-яким типом.
// Методи: Push, Pop, Len, IsEmpty
// Перевірка: тест має валідувати LIFO поведінку для int, string, custom struct.

type Stack[T any] struct {
	data []T
}

func (s *Stack[T]) Push(v T) {
	s.data = append(s.data, v)
}

func (s *Stack[T]) Pop() (T, bool) {
	var zero T
	if len(s.data) == 0 {
		return zero, false
	}
	v := s.data[len(s.data)-1]
	s.data = s.data[:len(s.data)-1]
	return v, true
}

func (s *Stack[T]) Len() int {
	return len(s.data)
}

func (s *Stack[T]) IsEmpty() bool {
	return len(s.data) == 0
}

// Завдання 2: Generic Map-Reduce
// Напишіть функцію MapReduce[T, U any](input []T, mapFn func(T) U, reduceFn func(U, U) U) U
// Map перетворює кожен елемент, Reduce згортає в одне значення.
// Перевірка: тест для суми квадратів int, конкатенації string, підрахунку унікальних значень.

func MapReduce[T, U any](input []T, mapFn func(T) U, reduceFn func(U, U) U) U {
	var zero U
	if len(input) == 0 {
		return zero
	}
	mapped := make([]U, len(input))
	for i, v := range input {
		mapped[i] = mapFn(v)
	}
	result := mapped[0]
	for i := 1; i < len(mapped); i++ {
		result = reduceFn(result, mapped[i])
	}
	return result
}

// Завдання 3: Type Constraint — Ordered
// Використовуйте constraints.Ordered для функції Min/Max, що працює з int, float, string.
// Перевірка: тест порівнює int, float64, string.

type Ordered interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~uintptr |
		~float32 | ~float64 | ~string
}

func Min[T Ordered](a, b T) T {
	if a < b {
		return a
	}
	return b
}

func Max[T Ordered](a, b T) T {
	if a > b {
		return a
	}
	return b
}

// Завдання 4: Generic Option Pattern (Functional Options)
// Реалізуйте конфігурацію сервера через Options: WithPort, WithTimeout, WithTLS.
// Структура Server має бути generic над типом конфігурації.
// Перевірка: тест створює сервер з різними опціями і перевіряє поля.

type ServerConfig struct {
	Port    int
	Timeout int
	TLS     bool
}

type Server[T any] struct {
	config T
}

type Option[T any] func(*T)

func WithPort(port int) Option[ServerConfig] {
	return func(c *ServerConfig) {
		c.Port = port
	}
}

func WithTimeout(timeout int) Option[ServerConfig] {
	return func(c *ServerConfig) {
		c.Timeout = timeout
	}
}

func WithTLS(enabled bool) Option[ServerConfig] {
	return func(c *ServerConfig) {
		c.TLS = enabled
	}
}

func NewServer[T any](config T, opts ...Option[T]) *Server[T] {
	for _, opt := range opts {
		opt(&config)
	}
	return &Server[T]{config: config}
}

func (s *Server[T]) Config() T {
	return s.config
}

// Завдання 5: Generic Result/Error Handling (Railway Oriented Programming)
type Result[T any] struct {
	value T
	err   error
}

func Ok[T any](v T) Result[T] {
	return Result[T]{value: v}
}

func Err[T any](e error) Result[T] {
	return Result[T]{err: e}
}

func (r Result[T]) IsOk() bool {
	return r.err == nil
}

func (r Result[T]) Unwrap() (T, error) {
	return r.value, r.err
}

func (r Result[T]) Map[U any](fn func(T) U) Result[U] {
	if r.err != nil {
		return Err[U](r.err)
	}
	return Ok(fn(r.value))
}

func (r Result[T]) FlatMap[U any](fn func(T) Result[U]) Result[U] {
	if r.err != nil {
		return Err[U](r.err)
	}
	return fn(r.value)
}

// Завдання 6: Generic Pool — безпечний пул об'єктів
// Реалізуйте sync.Pool-подібну структуру з Get/Put, generic над типом.
// Перевірка: конкурентний тест з -race, перевірка що об'єкти повторно використовуються.

type Pool[T any] struct {
	pool sync.Pool
	new  func() T
}

func NewPool[T any](newFn func() T) *Pool[T] {
	return &Pool[T]{
		pool: sync.Pool{New: func() any { return newFn() }},
		new:  newFn,
	}
}

func (p *Pool[T]) Get() T {
	return p.pool.Get().(T)
}

func (p *Pool[T]) Put(v T) {
	p.pool.Put(v)
}

// ============================================================================
// ПАМ'ЯТЬ — вправи з перевіркою через escape analysis та бенчмарки
// ============================================================================

// Завдання 7: Escape Analysis — знайти, що втікає на купу
// Функції нижче мають різні патерни. Запустіть: go build -gcflags="-m" .\01-generics-and-memory-exercises.go
// Позначте коментарями, що втікає, а що ні.

// escapeToHeap — вказівник на локальну змінну повертається
func escapeToHeap() *int {
	x := 42
	return &x
}

// staysOnStack — значення копіюється, вказівник не виходить
func staysOnStack() int {
	x := 42
	return x
}

// escapeViaInterface — присвоєння в interface{} призводить до escape
func escapeViaInterface() interface{} {
	x := 42
	return x
}

// escapeViaClosure — замикання, що захоплює змінну за адресою
func escapeViaClosure() func() int {
	x := 42
	return func() int {
		return x
	}
}

// noEscapeClosure — замикання, що копіює значення (Go 1.22+ може оптимізувати)
func noEscapeClosure() func() int {
	x := 42
	return func() int {
		return x // копія, якщо x не змінюється
	}
}

// sliceEscape — слайс, що розширюється за межі capacity
func sliceEscape() []int {
	s := make([]int, 0, 10)
	for i := 0; i < 20; i++ {
		s = append(s, i)
	}
	return s
}

// noSliceEscape — слайс у межах capacity
func noSliceEscape() []int {
	s := make([]int, 0, 20)
	for i := 0; i < 10; i++ {
		s = append(s, i)
	}
	return s
}

// Завдання 8: new vs make — розуміння різниці
// Виправте помилки у коді нижче (розкоментуйте і виправте)

func demonstrateNewMake() {
	// Помилка 1: new для slice — поверне *[]int (nil slice), а не []int
	// s1 := new([]int) // НЕПРАВИЛЬНО
	s1 := make([]int, 0, 10) // ПРАВИЛЬНО

	// Помилка 2: make для int — не компілюється
	// i1 := make(int) // НЕПРАВИЛЬНО
	i1 := new(int) // ПРАВИЛЬНО, *int з нулем

	// Помилка 3: new для map — поверне *map[K]V (nil map)
	// m1 := new(map[string]int) // НЕПРАВИЛЬНО
	m1 := make(map[string]int) // ПРАВИЛЬНО

	// Помилка 4: new для channel — поверне *chan T (nil chan)
	// c1 := new(chan int) // НЕПРАВИЛЬНО
	c1 := make(chan int, 1) // ПРАВИЛЬНО

	_ = s1
	_ = i1
	_ = m1
	_ = c1
}

// Завдання 9: Stack vs Heap allocation — вимірювання через runtime.ReadMemStats
// Функція алокує на стеку vs купі. Бенчмарк покаже різницю.

func allocateOnStack() {
	var arr [1024]byte
	_ = arr
}

func allocateOnHeap() *[]byte {
	arr := make([]byte, 1024)
	return &arr
}

func allocateLargeOnStack() {
	var arr [1024 * 1024]byte // 1MB — занадто велико для стеку, втікне
	_ = arr
}

// Завдання 10: GC Pressure — створення сміття
// Функція генерує багато короткоживучих об'єктів.
// Запустіть бенчмарк і подивіться на allocs/op.

func generateGCGarbage(n int) [][]byte {
	result := make([][]byte, n)
	for i := 0; i < n; i++ {
		result[i] = make([]byte, 100)
	}
	return result
}

func reuseBuffers(n int, pool *sync.Pool) [][]byte {
	result := make([][]byte, n)
	for i := 0; i < n; i++ {
		buf := pool.Get().([]byte)
		if cap(buf) < 100 {
			buf = make([]byte, 100)
		}
		buf = buf[:100]
		result[i] = buf
	}
	// Повертаємо в пул (в реальному коді — після використання)
	for i := 0; i < n; i++ {
		pool.Put(result[i])
	}
	return result
}

// Завдання 11: False Sharing — cache line padding
// Демонстрація false sharing при конкурентному інкременті.
// Запустіть бенчмарк з -race і без, порівняйте час.

type CounterNoPadding struct {
	val int64
}

type CounterWithPadding struct {
	val    int64
	_      [56]byte // padding до 64 байт (cache line)
}

func incrementNoPadding(c *CounterNoPadding, wg *sync.WaitGroup, iterations int) {
	defer wg.Done()
	for i := 0; i < iterations; i++ {
		atomic.AddInt64(&c.val, 1)
	}
}

func incrementWithPadding(c *CounterWithPadding, wg *sync.WaitGroup, iterations int) {
	defer wg.Done()
	for i := 0; i < iterations; i++ {
		atomic.AddInt64(&c.val, 1)
	}
}

// Завдання 12: Memory Layout — size/alignment
// Використовуйте unsafe.Sizeof, Alignof, Offsetof для аналізу структур.

type StructA struct {
	a bool
	b int64
	c int32
}

type StructBOptimized struct {
	b int64
	c int32
	a bool
}

func analyzeMemoryLayout() {
	fmt.Printf("StructA: size=%d, align=%d\n", unsafe.Sizeof(StructA{}), unsafe.Alignof(StructA{}))
	fmt.Printf("StructBOptimized: size=%d, align=%d\n", unsafe.Sizeof(StructBOptimized{}), unsafe.Alignof(StructBOptimized{}))
	
	var a StructA
	fmt.Printf("Offsets A: a=%d, b=%d, c=%d\n", 
		unsafe.Offsetof(a.a), unsafe.Offsetof(a.b), unsafe.Offsetof(a.c))
	
	var b StructBOptimized
	fmt.Printf("Offsets B: b=%d, c=%d, a=%d\n", 
		unsafe.Offsetof(b.b), unsafe.Offsetof(b.c), unsafe.Offsetof(b.a))
}

// ============================================================================
// MAIN — запуск демонстрацій
// ============================================================================

func main() {
	fmt.Println("=== Generics & Memory Exercises ===")
	fmt.Println()

	fmt.Println("1. Stack demo:")
	s := &Stack[int]{}
	s.Push(1); s.Push(2); s.Push(3)
	for !s.IsEmpty() {
		v, _ := s.Pop()
		fmt.Printf("  pop: %d\n", v)
	}

	fmt.Println("\n2. MapReduce demo:")
	sum := MapReduce([]int{1, 2, 3, 4, 5}, func(x int) int { return x * x }, func(a, b int) int { return a + b })
	fmt.Printf("  sum of squares 1..5 = %d\n", sum)

	fmt.Println("\n3. Min/Max demo:")
	fmt.Printf("  Min(10, 5) = %d, Max(10, 5) = %d\n", Min(10, 5), Max(10, 5))
	fmt.Printf("  Min(\"z\", \"a\") = %s, Max(\"z\", \"a\") = %s\n", Min("z", "a"), Max("z", "a"))

	fmt.Println("\n4. Server Options demo:")
	srv := NewServer(ServerConfig{}, WithPort(8080), WithTimeout(30), WithTLS(true))
	fmt.Printf("  config: %+v\n", srv.Config())

	fmt.Println("\n5. Result demo:")
	r := Ok(10).Map(func(x int) int { return x * 2 }).FlatMap(func(x int) Result[string] {
		return Ok(fmt.Sprintf("result: %d", x))
	})
	if v, _ := r.Unwrap(); v != "" {
		fmt.Printf("  %s\n", v)
	}

	fmt.Println("\n6. Pool demo:")
	pool := NewPool(func() *[]byte { b := make([]byte, 10); return &b })
	buf := pool.Get()
	fmt.Printf("  got buffer cap=%d\n", cap(*buf))
	pool.Put(buf)

	fmt.Println("\n7. Memory Layout:")
	analyzeMemoryLayout()

	fmt.Println("\n8. Escape Analysis (run: go build -gcflags=\"-m\"):")
	fmt.Println("  escapeToHeap, escapeViaInterface, escapeViaClosure, sliceEscape -> HEAP")
	fmt.Println("  staysOnStack, noEscapeClosure, noSliceEscape -> STACK (maybe)")

	fmt.Println("\n9. Run tests: go test -v -race .")
	fmt.Println("10. Run benchmarks: go test -bench=. -benchmem -race .")
}

// ============================================================================
// ДОДАТКОВІ ЗАВДАННЯ ДЛЯ САМОСТІЙНОЇ РОБОТИ
// ============================================================================

/*
ЗАВДАННЯ ДЛЯ ЗАКРІПЛЕННЯ (зробіть самі, потім перевірте тестами):

1. Generic Binary Search Tree
   - Реалізуйте Insert, Search, Delete для Ordered типів
   - Напишіть тест на правильність BST властивостей
   - Бенчмарк проти map[int]struct{}

2. Generic Ring Buffer (Circular Buffer)
   - Фіксований розмір, перезапис старих значень
   - Методи: Write, Read, Len, Cap
   - Конкурентний тест з -race

3. Generic LRU Cache
   - Використовуйте generics для Key, Value
   - O(1) Get/Put через map + doubly linked list
   - Тест на витіснення LRU елемента

4. Escape Analysis практика
   - Створіть 5 функцій з різними патернами escape
   - Запустіть go build -gcflags="-m" і задокументуйте результат
   - Спробуйте переписати, щоб уникнути escape (де можливо)

5. Memory Profile
   - Напишіть програму, що алокує 100MB різними способами
   - Використовуйте pprof для профілювання (go tool pprof)
   - Порівняйте stack vs heap allocations

6. False Sharing експеримент
   - Запустіть BenchmarkFalseSharingNoPadding vs WithPadding
   - Поясніть різницю в ns/op
   - Спробуйте з runtime.GOMAXPROCS(1) vs GOMAXPROCS(N)

7. Generic State Machine
   - Реалізуйте StateMachine[S, E comparable] (State, Event)
   - Методи: Transition, CurrentState, AddTransition
   - Тест на валідність переходів

8. Generic Pipeline
   - Pipeline[T any] з етапами: Source -> Transform -> Sink
   - Кожен етап — горутина з каналами
   - Graceful shutdown через context
   - Тест на обробку 10000 елементів без втрат
*/