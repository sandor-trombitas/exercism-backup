package airportrobot

// Write your code here.
// This exercise does not have tests for each individual task.
// Try to solve all the tasks first before running the tests.
type Greeter interface {
	LanguageName() string
	Greet(string) string
}

func SayHello(visitor string, greeter Greeter) string {
	return "I can speak " + greeter.LanguageName() + ": " + greeter.Greet(visitor)
}

type Italian struct {
}

func (l Italian) LanguageName() string {
	return "Italian"
}

func (l Italian) Greet(a string) string {
	return "Ciao " + a + "!"
}

type Portuguese struct {
}

func (l Portuguese) LanguageName() string {
	return "Portuguese"
}

func (l Portuguese) Greet(a string) string {
	return "Olá " + a + "!"
}
