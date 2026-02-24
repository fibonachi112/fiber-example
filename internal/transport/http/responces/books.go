package responces

type BooksCreateOneResponse struct {
	Id        int    `json:"id"`
	Title     string `json:"title"`
	CreatedAt string `json:"createdAt"`
}
