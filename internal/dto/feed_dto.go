package dto

// Satu item feed berupa aktivitas rute. Field FeedItem ikut "diratakan" di JSON,
// jadi bentuknya sama seperti item aktivitas yang sudah ada, ditambah "kind".
type FeedActivity struct {
	Kind string `json:"kind"` // selalu "activity"
	FeedItem
}

// Satu item feed berupa post foto.
type FeedPost struct {
	Kind string `json:"kind"` // selalu "post"
	PostResponse
}
