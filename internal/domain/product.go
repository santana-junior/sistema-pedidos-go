package domain

type Product struct {
	ID          int64      `json:"id"`
	Name        string     `json:"name"`
	Description string     `json:"description"`
	Price       float64    `json:"price"`
	ImgUrl      string     `json:"img_url"`
	Categories  []Category `json:"categories"`
}
