package model

type Department struct {
	ID        string  `json:"id"`
	Name      string  `json:"name"`
	ParentID  *string `json:"parent_id"`
	SearchKey *string `json:"search_key"`
}

type DepartmentResponse struct {
	Departments []Department `json:"departments"`
}
