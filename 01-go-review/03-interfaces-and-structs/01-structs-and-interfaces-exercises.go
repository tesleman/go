package main

import "fmt"

// ---------------------------------------------------------------------------
// Урок 3: Структури та Інтерфейси — вправи для саморозбору.
//
// Інструкція: кожна функція містить TODO. Допиши код самостійно,
// запусти `go run -race .` і перевір вивід.
// ---------------------------------------------------------------------------

// ===========================================================================
// Вправа 1. Банківський рахунок — методи з перевіркою.
// ===========================================================================

type Account struct {
	Owner   string
	Balance float64
}

// Deposit додає amount до балансу. Повертає помилку, якщо amount <= 0.
func (a *Account) Deposit(amount float64) error {
	if amount <= 0 {
		return fmt.Errorf("amount має бути позитивним")
	}
	a.Balance += amount
	return nil
}

// Withdraw знімає суму з балансу. Повертає помилку, якщо сума <= 0
// або якщо на рахунку недостатньо коштів.
func (a *Account) Withdraw(amount float64) error {
	if amount <= 0 {
		return fmt.Errorf("amount має бути позитивним")
	}
	if a.Balance < amount {
		return fmt.Errorf("недостатньо коштів")
	}
	a.Balance -= amount
	return nil
}

// String повертає відформатований рядок рахунку.
func (a Account) String() string {
	return fmt.Sprintf("%s: %.2f", a.Owner, a.Balance)
}

func exercise1() {
	acc := Account{Owner: "Іван", Balance: 1000}

	if err := acc.Deposit(500); err != nil {
		fmt.Println("Deposit error:", err)
	}
	if err := acc.Withdraw(200); err != nil {
		fmt.Println("Withdraw error:", err)
	}
	if err := acc.Withdraw(5000); err != nil {
		fmt.Println("Withdraw error:", err) // очікується: недостатньо коштів
	}
	if err := acc.Deposit(-100); err != nil {
		fmt.Println("Deposit error:", err) // очікується: amount має бути позитивним
	}

	fmt.Println(acc.String()) // Очікується: Іван: 1300.00
}

// ===========================================================================
// Вправа 2. Вбудовування — Стрічка містить Пристрій.
// ===========================================================================

type Device struct {
	Brand string
	Model string
	IsOn  bool
}

func (d *Device) PowerOn()  { d.IsOn = true }
func (d *Device) PowerOff() { d.IsOn = false }

// Створи структуру Phone з вбудованим *Device та полем Number string.
// Додай метод Call(number string) string, який:
// - якщо телефон вимкнений — повертає "Телефон вимкнений"
// - якщо ввімкнений — повертає "Зв'язок з <number> через <Brand> <Model>"
type Phone struct {
	*Device
	Number string
}

// Метод Call на *Phone
func (p *Phone) Call(number string) string {
	if !p.IsOn {
		return "Телефон вимкнений"
	}
	return fmt.Sprintf("Зв'язок з %s через %s %s", number, p.Brand, p.Model)
}

func exercise2() {
	phone := &Phone{
		Device: &Device{Brand: "Samsung", Model: "Galaxy", IsOn: false},
		Number: "+380501234567",
	}

	fmt.Println(phone.Call("+380671112233")) // очікується: Телефон вимкнений

	phone.PowerOn()
	fmt.Println(phone.Call("+380671112233")) // очікується: Зв'язок з +380671112233 через Samsung Galaxy

	phone.PowerOff()
	fmt.Println(phone.IsOn) // очікується: false
}

// ===========================================================================
// Вправа 3. Інтерфейс Operator — неявне задоволення.
// ===========================================================================

type Operator interface {
	Apply(a, b float64) float64
	Symbol() string
}

// Створи типи Add, Subtract, Multiply, Divide, кожен з методами Apply та Symbol.
// Divide.Apply має повертати 0, якщо b == 0 (уникнення ділення на нуль).
type Add struct{}
type Subtract struct{}
type Multiply struct{}
type Divide struct{}

func (Add) Apply(a, b float64) float64 {
	return a + b
}
func (Add) Symbol() string {
	return "+"
}

func (Subtract) Apply(a, b float64) float64 {
	return a - b
}
func (Subtract) Symbol() string {
	return "-"
}

func (Multiply) Apply(a, b float64) float64 {
	return a * b
}
func (Multiply) Symbol() string {
	return "*"
}

func (Divide) Apply(a, b float64) float64 {
	if b == 0 {
		return 0
	}
	return a / b
}
func (Divide) Symbol() string {
	return "/"
}

func Calculate(op Operator, a, b float64) float64 {
	return op.Apply(a, b)
}

func exercise3() {
	ops := []Operator{
		Add{},
		Subtract{},
		Multiply{},
		Divide{},
	}

	for _, op := range ops {
		result := Calculate(op, 10, 4)
		fmt.Printf("10 %s 4 = %.2f\n", op.Symbol(), result)
	}
}

// ===========================================================================
// Вправа 4. Інтерфейс із nil всередині — безпечна робота.
// ===========================================================================

type Speaker interface {
	Say() string
}

type Person struct {
	Name string
}

func (p *Person) Say() string {
	return "Привіт, я " + p.Name
}

func exercise4() {
	var s Speaker = (*Person)(nil)

	// Перевірка s == nil дасть false, але виклик s.Say() призведе до паніки.
	// TODO: використовуй type assertion, щоб безпечно викликати s.Say()
	// тільки якщо s містить не nil *Person.
	// Інакше виведи "Спикер порожній".
	if p, ok := s.(*Person); ok && p != nil {
		fmt.Println(p.Say())
	} else {
		fmt.Println("Спикер порожній")
	}
}

// ===========================================================================
// Вправа 5. Геометричні фігури — інтерфейс Shape.
// ===========================================================================

type Shape interface {
	Area() float64
	Perimeter() float64
}

// Створи типи Rectangle, Circle, Triangle з полями та методами Area і Perimeter.
// Triangle: сторони A, B, C float64. Area через формулу Герона.
// Circle: Radius float64. Perimeter = 2 * π * r.
// Rectangle: Width, Height float64.
type Rectangle struct {
	Width, Height float64
}
type Circle struct {
	Radius float64
}
type Triangle struct {
	A, B, C float64
}

func (r Rectangle) Area() float64 {
	return r.Width * r.Height
}
func (r Rectangle) Perimeter() float64 {
	return 2 * (r.Width + r.Height)
}

func (c Circle) Area() float64 {
	return 3.14 * c.Radius * c.Radius
}
func (c Circle) Perimeter() float64 {
	return 2 * 3.14 * c.Radius
}

func (t Triangle) Area() float64 {
	s := (t.A + t.B + t.C) / 2
	return (s * (s - t.A) * (s - t.B) * (s - t.C)) // формула Герона (без кореня для простоти)
}
func (t Triangle) Perimeter() float64 {
	return t.A + t.B + t.C
}

func PrintShapeInfo(s Shape) {
	fmt.Printf("Площа: %.2f, Периметр: %.2f\n", s.Area(), s.Perimeter())
}

func exercise5() {
	shapes := []Shape{
		Rectangle{Width: 3, Height: 4},
		Circle{Radius: 5},
		Triangle{A: 3, B: 4, C: 5},
	}

	for _, s := range shapes {
		PrintShapeInfo(s)
	}
}

// ===========================================================================
// Вправа 6. Type switch — обробка різних помилок.
// ===========================================================================

type AppError struct {
	Code    int
	Message string
}

func (e *AppError) Error() string {
	return fmt.Sprintf("[%d] %s", e.Code, e.Message)
}

type NotFoundError struct {
	Resource string
}

func (e *NotFoundError) Error() string {
	return fmt.Sprintf("не знайдено: %s", e.Resource)
}

func HandleError(err error) {
	switch e := err.(type) {
	case *AppError:
		fmt.Println("Код помилки:", e.Code)
	case *NotFoundError:
		fmt.Println("Ресурс не знайдено:", e.Resource)
	default:
		fmt.Println("Невідома помилка:", err)
	}
}

func exercise6() {
	HandleError(&AppError{Code: 404, Message: "Not found"})
	HandleError(&NotFoundError{Resource: "user/42"})
	HandleError(fmt.Errorf("something went wrong"))
}

func main() {
	exercise1()
	exercise2()
	exercise3()
	exercise4()
	exercise5()
	exercise6()
}
