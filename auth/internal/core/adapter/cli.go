package adapter

import "fmt"

type CLI struct {
}

func NewCLI() CLI {
	return CLI{}
}

func (c CLI) Send(email string, body string) error {
	fmt.Printf("To: %s\nSubject: Восстановление пароля\n\n%s\n", email, body)

	return nil
}
