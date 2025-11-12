package model

type Error struct {
	Code int
	Err  error
}

func (e Error) Error() string {
	return e.Err.Error()
}

func (e Error) Valid() bool {
	return e.Code == 0
}
