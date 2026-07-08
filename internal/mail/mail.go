package mail

type mail struct {
}

type Mail interface {
	// TODO : implement mail related APIs here
}

func NewMail() Mail {
	return &mail{}
}
