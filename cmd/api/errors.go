package main

type ApiError struct {
	Err    error
	Status int
}

func (ae ApiError) Error() string {
	return ae.Err.Error()
}

func (app *application) apiError(err error, status int) error {
	return ApiError{
		Err:    err,
		Status: status,
	}
}
