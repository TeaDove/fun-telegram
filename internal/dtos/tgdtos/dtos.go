package tgdtos

type DTO interface {
	TGType() TGType
}

type Record[T DTO] struct {
	Type    TGType `json:"type"`
	Payload T      `json:"payload"`
}

func NewRecord[T DTO](payload T) Record[T] {
	return Record[T]{Type: payload.TGType(), Payload: payload}
}

type Chat struct {
	PeerIDs []int64 `json:"peer_ids"`
	Title   string  `json:"title"`
}

func (Chat) TGType() TGType {
	return TGTypeChat
}

type Author struct {
	ID       int64  `json:"id,string"`
	Name     string `json:"name,omitempty"`
	Username string `json:"username,omitempty"`
}

func (Author) TGType() TGType {
	return TGTypeAuthor
}

type Topic struct {
	PeerID int64  `json:"peer_id,string"`
	ID     int    `json:"id"`
	Title  string `json:"title"`
}

func (Topic) TGType() TGType {
	return TGTypeTopic
}

type Message struct {
	Media     *Media `json:"media,omitempty"`
	GroupedID int64  `json:"grouped_id,string,omitempty"`
	PeerID    int64  `json:"peer_id,string"`
	ID        int    `json:"id"`
	Date      int64  `json:"date"`
	AuthorID  int64  `json:"author_id,string,omitempty"`
	Text      string `json:"text,omitempty"`
	ReplyTo   int    `json:"reply_to,omitempty"`
	TopicID   int    `json:"topic_id,omitempty"`
}

func (Message) TGType() TGType {
	return TGTypeMessage
}
