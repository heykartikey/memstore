package entities

type Result struct {
	Data any
	Err  error
}

func NewResult(data any, err error) Result {
	return Result{
		Data: data,
		Err:  err,
	}
}

func (r Result) IsError() bool {
	return r.Err != nil
}

func (r Result) IsNil() bool {
	return r.Data == nil
}

func (r Result) String() string {
	if r.IsError() {
		return "-" + r.Err.Error()
	}

	if r.IsNil() {
		return "nil"
	}

	return r.Data.(string) // Assuming Data is always a string when not nil
}
