package exception

type GenericSpecificationException struct {
	Message string
}

func NewGenericSpecificationError(message string) GenericSpecificationException {
	return GenericSpecificationException{Message: message}
}

func (e GenericSpecificationException) Error() string {
	return e.Message
}
