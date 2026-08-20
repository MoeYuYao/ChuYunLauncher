package xbox

type XboxAurhotizeRequest[T any] struct{
	Properties T
	RelyingParty string
	TokenType string
}