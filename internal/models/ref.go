package models

// Ref is a common ref field for mose models
// where there is one key of type int.
type Ref struct {
	Keys struct {
		ID int `json:"id"`
	} `json:"keys"`
	Descr string `json:"descr"`
}

// CodeRef is a descriptive reference to a model whose primary key is code.
type CodeRef struct {
	Keys struct {
		Code string `json:"code"`
	} `json:"keys"`
	Descr string `json:"descr"`
}
