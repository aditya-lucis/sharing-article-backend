package dto

type PostRequest struct {
	Title    string `json:"title" validate:"required,min=20"`                                           // minimal 20 karakter
	Content  string `json:"content" validate:"required,min=200"`                                        // minimal 200 karakter
	Category string `json:"category" validate:"required,min=3"`                                         // minimal 3 karakter[cite: 2]
	Status   string `json:"status" validate:"required,oneof=publish draft thrash Publish Draft Thrash"` // pilih antara publish, draft, thrash[cite: 2]
}
