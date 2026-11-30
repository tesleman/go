package main

import (
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"unsafe"
)

func TestStack(t *testing.T) {
	s := &Stack[int]{}
	if !s.IsEmpty() {
		t.Fatal("new stack should be empty")
	}

	s.Push(1)
	s.Push(2)
	s.Push(3)

	if s.Len() != 3 {
		t.Fatalf("len=3, got %d", s.Len())
	}

	v, ok := s.Pop()
	if !ok || v != 3 {
		t.Fatalf("pop: got %d, ok=%v, want 3, true", v, ok)
	}

	v, ok = s.Pop()
	if !ok || v != 2 {
		t.Fatalf("pop: got %d, ok=%v, want 2, true", v, ok)
	}

	v, ok = s.Pop()
	if !ok || v != 1 {
		t.Fatalf("pop: got %d, ok=%v, want 1, true", v, ok)
	}

	_, ok = s.Pop()
	if ok {
		t.Fatal("pop from empty should return false")
	}

	// Тест з string
	ss := &Stack[string]{}
	ss.Push("a")
	ss.Push("b")
	if v, _ := ss.Pop(); v != "b" {
		t.Fatal("string stack LIFO failed")
	}

	// Тест з custom struct
	type Point struct { X, Y int }
	sp := &Stack[Point]{}
	sp.Push(Point{1, 2})
	if v, _ := sp.Pop(); v != (Point{1, 2}) {
		t.Fatal("struct stack failed")
	}
}

func TestMapReduce(t *testing.T) {
	// Сума квадратів
	input := []int{1, 2, 3, 4}
	sumSq := MapReduce(input, func(x int) int { return x * x }, func(a, b int) int { return a + b })
	if sumSq != 30 { // 1+4+9+16=30
		t.Fatalf("sum squares: got %d, want 30", sumSq)
	}

	// Конкатенація строк
	strs := []string{"a", "b", "c"}
	concat := MapReduce(strs, func(s string) string { return s + s }, func(a, b string) string { return a + b })
	if concat != "aabbcc" {
		t.Fatalf("concat: got %s, want aabbcc", concat)
	}

	// Унікальні значення через map
	unique := MapReduce([]int{1, 2, 2, 3, 3, 3},
		func(x int) map[int]bool { return map[int]bool{x: true} },
		func(a, b map[int]bool) map[int]bool {
			for k := range b { a[k] = true }
			return a
		})
	if len(unique) != 3 {
		t.Fatalf("unique count: got %d, want 3", len(unique))
	}

	// Порожній слайс
	var empty []int
	result := MapReduce(empty, func(x int) int { return x }, func(a, b int) int { return a + b })
	if result != 0 {
		t.Fatalf("empty slice: got %d, want 0", result)
	}
}

func TestMinMax(t *testing.T) {
	if Min(5, 3) != 3 { t.Fatal("Min int") }
	if Min(3.14, 2.71) != 2.71 { t.Fatal("Min float") }
	if Min("zebra", "apple") != "apple" { t.Fatal("Min string") }

	if Max(5, 3) != 5 { t.Fatal("Max int") }
	if Max(3.14, 2.71) != 3.14 { t.Fatal("Max float") }
	if Max("zebra", "apple") != "zebra" { t.Fatal("Max string") }
}

func TestServerOptions(t *testing.T) {
	s1 := NewServer(ServerConfig{}, WithPort(8080), WithTimeout(30))
	if s1.Config().Port != 8080 || s1.Config().Timeout != 30 || s1.Config().TLS {
		t.Fatalf("server1: %+v", s1.Config())
	}

	s2 := NewServer(ServerConfig{Port: 3000}, WithTLS(true))
	if s2.Config().Port != 3000 || s2.Config().TLS != true {
		t.Fatalf("server2: %+v", s2.Config())
	}
}

func TestResult(t *testing.T) {
	ok := Ok(42)
	if !ok.IsOk() { t.Fatal("Ok should be ok") }
	v, err := ok.Unwrap()
	if v != 42 || err != nil { t.Fatal("unwrap ok") }

	mapped := ok.Map(func(x int) string { return fmt.Sprintf("v=%d", x) })
	if !mapped.IsOk() { t.Fatal("map should preserve ok") }
	if v, _ := mapped.Unwrap(); v != "v=42" { t.Fatal("map value") }

	errResult := Err[int](fmt.Errorf("boom"))
	if errResult.IsOk() { t.Fatal("Err should not be ok") }
	if _, err := errResult.Unwrap(); err == nil { t.Fatal("unwrap err should return error") }

	// FlatMap
	chained := ok.FlatMap(func(x int) Result[string] {
		if x > 0 {
			return Ok("positive")
		}
		return Err[string](fmt.Errorf("not positive"))
	})
	if !chained.IsOk() { t.Fatal("flatmap ok") }
	if v, _ := chained.Unwrap(); v != "positive" { t.Fatal("flatmap value") }
}

func TestPool(t *testing.T) {
	pool := NewPool(func() *[]byte {
		b := make([]byte, 100)
		return &b
	})

	// Отримуємо об'єкт
	buf1 := pool.Get()
	if cap(*buf1) != 100 {
		t.Fatalf("pool get: cap=%d", cap(*buf1))
	}

	// Повертаємо і отримуємо знову — має бути той самий (або новий)
	pool.Put(buf1)
	_ = pool.Get()

	// Конкурентний тест
	var wg sync.WaitGroup
	const workers = 10
	const ops = 1000

	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < ops; j++ {
				b := pool.Get()
				_ = b
				pool.Put(b)
			}
		}()
	}
	wg.Wait()
}

func TestEscapeAnalysis(t *testing.T) {
	// Цей тест перевіряє, що код компілюється.
	// Escape analysis перевіряється вручну: go build -gcflags="-m" ...
	_ = escapeToHeap()
	_ = staysOnStack()
	_ = escapeViaInterface()
	_ = escapeViaClosure()
	_ = noEscapeClosure()
	_ = sliceEscape()
	_ = noSliceEscape()
}

func TestNewMake(t *testing.T) {
	demonstrateNewMake()
	// Якщо компілюється — тест пройшов
}

func TestMemoryLayout(t *testing.T) {
	var a StructA
	var b StructBOptimized
	sizeA := unsafe.Sizeof(a)
	sizeB := unsafe.Sizeof(b)
	if sizeB > sizeA {
		t.Fatalf("optimized struct larger: %d > %d", sizeB, sizeA)
	}
}

func TestGCGarbage(t *testing.T) {
	// Просто перевірка що працює без паніки
	_ = generateGCGarbage(100)

	pool := &sync.Pool{New: func() any { return make([]byte, 100) }}
	_ = reuseBuffers(100, pool)
}

func TestFalseSharing(t *testing.T) {
	const iterations = 100000

	// No padding
	c1 := &CounterNoPadding{}
	var wg1 sync.WaitGroup
	wg1.Add(2)
	go incrementNoPadding(c1, &wg1, iterations)
	go incrementNoPadding(c1, &wg1, iterations)
	wg1.Wait()
	if c1.val != 2*iterations {
		t.Fatalf("no padding: got %d, want %d", c1.val, 2*iterations)
	}

	// With padding
	c2 := &CounterWithPadding{}
	var wg2 sync.WaitGroup
	wg2.Add(2)
	go incrementWithPadding(c2, &wg2, iterations)
	go incrementWithPadding(c2, &wg2, iterations)
	wg2.Wait()
	if c2.val != 2*iterations {
		t.Fatalf("with padding: got %d, want %d", c2.val, 2*iterations)
	}
}

func BenchmarkStack(b *testing.B) {
	s := &Stack[int]{}
	for i := 0; i < b.N; i++ {
		s.Push(i)
		_, _ = s.Pop()
	}
}

func BenchmarkMapReduce(b *testing.B) {
	input := make([]int, 1000)
	for i := range input {
		input[i] = i
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = MapReduce(input, func(x int) int { return x * 2 }, func(a, b int) int { return a + b })
	}
}

func BenchmarkPool(b *testing.B) {
	pool := NewPool(func() *[]byte {
		buf := make([]byte, 1024)
		return &buf
	})
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			buf := pool.Get()
			_ = buf
			pool.Put(buf)
		}
	})
}

func BenchmarkAllocateStack(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		allocateOnStack()
	}
}

func BenchmarkAllocateHeap(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_ = allocateOnHeap()
	}
}

func BenchmarkLargeStack(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		allocateLargeOnStack()
	}
}

func BenchmarkGCGarbage(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_ = generateGCGarbage(100)
	}
}

func BenchmarkReuseBuffers(b *testing.B) {
	pool := &sync.Pool{New: func() any { return make([]byte, 100) }}
	b.ReportAllocs()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			_ = reuseBuffers(100, pool)
		}
	})
}

func BenchmarkFalseSharingNoPadding(b *testing.B) {
	c := &CounterNoPadding{}
	b.ReportAllocs()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			atomic.AddInt64(&c.val, 1)
		}
	})
}

func BenchmarkFalseSharingWithPadding(b *testing.B) {
	c := &CounterWithPadding{}
	b.ReportAllocs()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			atomic.AddInt64(&c.val, 1)
		}
	})
}