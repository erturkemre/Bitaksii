package dto

type PaginationParams struct {
	Page     int64 `query:"page"`
	PageSize int64 `query:"pageSize"`
}

func (p *PaginationParams) GetPage() int64 {
	if p.Page <= 0 {
		return 1
	}
	return p.Page
}

func (p *PaginationParams) GetPageSize() int64 {
	if p.PageSize <= 0 || p.PageSize > 100 {
		return 20
	}
	return p.PageSize
}

func (p *PaginationParams) GetSkip() int64 {
	return (p.GetPage() - 1) * p.GetPageSize()
}
