package handler

type lendHandler struct {
	// TODO : implement lend related APIs here
}

type LendHandler interface {
}

func NewLendHandler() LendHandler {
	return &lendHandler{}
}
