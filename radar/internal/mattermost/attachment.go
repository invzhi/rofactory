package mattermost

type Field struct {
	Short bool   `json:"short"`
	Title string `json:"title"`
	Value string `json:"value"`
}

type Attachment struct {
	Fallback string `json:"fallback"`
	// Color    string `json:"color"`
	// Pretext string `json:"pretext"`
	// Text    string `json:"text"`
	// AuthorName string  `json:"author_name"`
	// AuthorIcon string  `json:"author_icon"`
	// AuthorLink string  `json:"author_link"`
	Title     string  `json:"title"`
	TitleLink string  `json:"title_link"`
	Fields    []Field `json:"fields"`
	// ImageURL  string  `json:"image_url"`
}

type Webhook struct {
	Text        string       `json:"text"`
	Attachments []Attachment `json:"attachments"`
}
