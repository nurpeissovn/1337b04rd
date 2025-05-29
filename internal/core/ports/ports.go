package ports

type PostService interface {
	GetAllPost()
}

type PostRepo interface{
	GetAllPost() (domain.Post, error)
}


