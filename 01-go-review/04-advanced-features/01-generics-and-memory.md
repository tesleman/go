# Урок 4: Дженерики та Робота з Пам'яттю

## 1. Дженерики (Generics) — аналог TS Generics

Починаючи з Go 1.18, мова підтримує дженерики через параметри типів. Це дозволяє писати одну функцію або структуру, що працює з різними типами, без дублювання коду.

### Дженерична функція

```go
package main

import "fmt"

func Sum[T int | float64](a, b T) T {
    return a + b
}

func main() {
    fmt.Println(Sum(5, 10))       // 15 (int)
    fmt.Println(Sum(3.14, 2.71))  // 5.85 (float64)
    // fmt.Println(Sum(5, 10.5))   // ПОМИЛКА: cannot infer T (int vs float64)
    fmt.Println(Sum(5.0, 10.5))   // OK: 15.5 (float64)
}
```

`[T int | float64]` означає: параметр типу `T` може бути лише `int` або `float64`. Спроба викликати `Sum("a", "b")` не скомпілюється. **Важливо:** обидва аргументи мають бути **одного конкретного типу** `T`.

### Дженерична структура

```go
type Box[T any] struct {
    Value T
}

func (b Box[T]) Get() T {
    return b.Value
}

func main() {
    intBox := Box[int]{Value: 42}
    strBox := Box[string]{Value: "hello"}
    userBox := Box[User]{Value: User{Name: "Alice", Age: 30}}

    fmt.Println(intBox.Get())    // 42
    fmt.Println(strBox.Get())    // hello
    fmt.Println(userBox.Get())   // {Alice 30}
}
```

`Box[T any]` — структурна шаблонна форма. `any` — це псевдонім для `interface{}`, тобто будь-який тип. Створюємо екземпляри через `Box[int]{}` і `Box[string]{}` — кожен має власний тип `Value`.

### Обмеження через інтерфейс (Type Constraint)

```go
type Stringer interface {
    String() string
}

func Print[T Stringer](v T) {
    fmt.Println(v.String())
}

type User struct {
    Name string
    Age  int
}

func (u User) String() string {
    return fmt.Sprintf("User(%s, %d)", u.Name, u.Age)
}

func main() {
    Print(User{Name: "Alice", Age: 30})  // User(Alice, 30)
    Print(&User{Name: "Bob", Age: 25})   // User(Bob, 25) — pointer теж працює

    a := User{Name: "Bob", Age: 25}
    b := &a
    Print(*b)
}
```

Тут `T` має реалізувати метод `String() string`. Це аналог TS `T extends Stringer`.

### Порівняння з TS

```go
// Go
func Sum[T int | float64](a, b T) T { return a + b }
```

```ts
// TS
function sum<T extends number>(a: T, b: T): T {
    return a + b
}
```

**Головна різниця:** Go генерує окремий машинний код для кожного конкретного типу (мономорфізація). TS стирає типи під час компіляції (type erasure). Отже Go дженерики працюють швидше, але TS дає більшу гнучкість на етапі розробки.

> **Коли краще Go:** коли потрібна висока продуктивність з універсальними функціями. **Коли краще TS:** коли потрібна гнучкість та швидка розробка.

---

## 2. Робота з Пам'яттю — аналог GC у Node.js, але з контролем

Go має власний збирач сміття (Garbage Collector, GC). На відміну від Java або Node.js, програміст може впливати на те, де знаходиться змінна: на стеку чи на купі.

### Стек проти Купи

- **Стек (Stack):** швидке виділення, автоматичне звільнення при виході з функції. Містять локальні змінні, що не виходять за межі функції.
- **Куча (Heap):** повільніше виділення, підлядає GC. Використовується для великих об'єктів або тих, що повертаються з функції.

### Escape Analysis

Компілятор Go сам визначає, куди потрапить змінна. Якщо вказівник на локальну змінну повертається з функції, змінна "втікає" (escapes) на купу.

Перевірити можна командою:

```bash
go build -gcflags="-m" .
```

### Приклад: stack vs heap

```go
package main

import "fmt"

type Big struct {
    Data [1024]byte
}

// Повертає вказівник — Big втікає на купу
func NewBig() *Big {
    b := Big{}
    return &b
}

// Не повертає вказівник — Big залишається на стеку
func UseBig() {
    b := Big{}
    fmt.Println(len(b.Data))
}

func main() {
    _ = NewBig()
    UseBig()
}
```

Запусти аналіз:

```bash
go build -gcflags="-m" main.go
```

Ти побачиш повідомлення про те, що `b` у `NewBig` escapes to heap, а у `UseBig` — ні.

### `new` проти `make`

```go
// new(T) повертає *T, обнулену пам'ять
ptr := new(int) // *int, значення 0

// make(T, args) використовується лише для slice, map, chan
s := make([]int, 0, 10)
m := make(map[string]int)
c := make(chan int, 1)
```

### Garbage Collector

GC у Go — конкурентний триколірний mark-and-sweep з низькими паузами (~µs). Він працює у фоні і не блокує програму на довгий час.

> **Від Node.js (V8):**
> - GC у Go і V8 — обидва concurrent, обидва працюють у фоні.
> - **Головна різниця:** у Go можна **побачити** Escape Analysis (`go build -gcflags="-m"`). У Node.js — ні.
> - Go: можна виділити на стеку або на купі. Node.js: все на купі V8.
> - Go: GC паузи ~sub-microsecond. V8: теж низькі, але Go краще для low-latency.

> **Коли краще Go:** коли потрібен контроль над пам'яттю + мінімальні паузи GC. **Коли краще Node.js:** коли немає потреби у тонкому контролі пам'яті.