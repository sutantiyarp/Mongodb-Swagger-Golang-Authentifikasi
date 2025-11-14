package model

type MetaInfo struct {
	Page   int    `json:"page"`
	Limit  int    `json:"limit"`
	Total  int    `json:"total"`
	Pages  int    `json:"pages"`
	SortBy string `json:"sortBy"`
	Order  string `json:"order"`
	Search string `json:"search"`
}

type AlumniResponse struct {
	Data []Alumni `json:"data"`
	Meta MetaInfo `json:"meta"`
}

type PekerjaanAlumniResponse struct {
	Data []PekerjaanAlumni `json:"data"`
	Meta MetaInfo          `json:"meta"`
}

type LoginResponse struct {
	Success bool         `json:"success"`
	Message string       `json:"message"`
	Token   string       `json:"token"`
	User    UserResponse `json:"user"`
}

type SuccessResponse struct {
	Success bool        `json:"success" example:"true"`
	Message string      `json:"message" example:"Operation successful"`
	ID      string      `json:"id,omitempty" example:"507f1f77bcf86cd799439011"`
}

type ErrorResponse struct {
	Success bool   `json:"success" example:"false"`
	Message string `json:"message" example:"Error message"`
	Error   string `json:"error,omitempty" example:"Detailed error"`
}

type UserListResponse struct {
	Success bool          `json:"success" example:"true"`
	Message string        `json:"message" example:"Data user berhasil diambil"`
	Data    []UserResponse `json:"data"`
	Total   int64         `json:"total"`
	Page    int64         `json:"page"`
	Limit   int64         `json:"limit"`
}

type PekerjaanListResponse struct {
	Success bool              `json:"success" example:"true"`
	Message string            `json:"message" example:"Data berhasil diambil"`
	Data    []PekerjaanAlumni `json:"data"`
}

type PekerjaanDetailResponse struct {
	Success bool             `json:"success" example:"true"`
	Message string           `json:"message" example:"Data berhasil diambil"`
	Data    PekerjaanAlumni  `json:"data"`
}

type FileListResponse struct {
	Success bool                 `json:"success" example:"true"`
	Message string               `json:"message" example:"Files retrieved successfully"`
	Data    []FileUploadResponse `json:"data"`
}
