package protocol

func (e *ProviderError) Error() string {
	if e == nil || e.Message == "" {
		return "provider error"
	}
	return e.Message
}
