package main

type SessionResponse struct {
	PxgRetVal string `json:"PxgRetVal"`
}

type ErrorResponse struct {
	PxgError struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	} `json:"PxgError"`
}

type InclusionValue struct {
	ExType int    `json:"ex_type"`
	Str2   string `json:"str2"`
	StrOp  int    `json:"str_op"`
}

type Inclusion struct {
	Type  string         `json:"type"`
	Value InclusionValue `json:"value"`
}

type Category struct {
	Name         string      `json:"name"`
	CategoryType int         `json:"CategoryType"`
	Inclusions   []Inclusion `json:"inclusions"`
}

type GetCategoryResponse struct {
	PxgError *struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	} `json:"PxgError"`
	PCategory struct {
		Name       string      `json:"name"`
		Inclusions []Inclusion `json:"inclusions"`
	} `json:"pCategory"`
}
