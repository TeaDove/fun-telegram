package llmdtos

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type Request struct {
	Messages []Message
}

type Usage struct {
	InputTokens       int64
	OutputTokens      int64
	CachedInputTokens int64
}

func (u Usage) TotalTokens() int64 {
	return u.InputTokens + u.OutputTokens
}

type Response struct {
	Model string
	Text  string
	Usage Usage
}
