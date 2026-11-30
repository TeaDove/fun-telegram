package tgdtos

type Media struct {
	Type        string         `json:"type"`
	ID          int64          `json:"id,string,omitempty"`
	Date        int            `json:"date,omitempty"`
	FileName    string         `json:"file_name,omitempty"`
	MIMEType    string         `json:"mime_type,omitempty"`
	Size        int64          `json:"size,omitempty"`
	Width       int            `json:"width,omitempty"`
	Height      int            `json:"height,omitempty"`
	Duration    float64        `json:"duration,omitempty"`
	Title       string         `json:"title,omitempty"`
	Performer   string         `json:"performer,omitempty"`
	Emoji       string         `json:"emoji,omitempty"`
	Video       bool           `json:"video,omitempty"`
	Audio       bool           `json:"audio,omitempty"`
	Voice       bool           `json:"voice,omitempty"`
	Round       bool           `json:"round,omitempty"`
	Animated    bool           `json:"animated,omitempty"`
	Sticker     bool           `json:"sticker,omitempty"`
	CustomEmoji bool           `json:"custom_emoji,omitempty"`
	HasStickers bool           `json:"has_stickers,omitempty"`
	LivePhoto   bool           `json:"live_photo,omitempty"`
	Spoiler     bool           `json:"spoiler,omitempty"`
	TTLSeconds  int            `json:"ttl_seconds,omitempty"`
	Details     map[string]any `json:"details,omitempty"`
	Attachments []*Media       `json:"attachments,omitempty"`
}
