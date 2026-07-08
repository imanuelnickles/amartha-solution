package handler

type userHandler struct {
	// TODO : implement user related APIs here
}

type UserHandler interface {
}

func NewUserHandler() UserHandler {
	return &userHandler{}
}
