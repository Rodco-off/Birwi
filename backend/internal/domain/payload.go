package domain

type FindCompanyPayload struct {
	EmitterID   int    `json:"emitter_id"`
	CompanyName string `json:"company_name"`
}

type FetchCompanyFullPayload struct {
	CompanyID uint   `json:"company_id"`
	INN       string `json:"inn"`
}
