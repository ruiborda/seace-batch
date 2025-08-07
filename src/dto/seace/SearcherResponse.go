package seace

type SearchResponse struct {
	Data     *[]*SearchResponseContratacion `json:"data"`
	Pageable SearchResponsePageable         `json:"pageable"`
}

type SearchResponseContratacion struct {
	Secuencia                  int     `json:"secuencia"`
	IDContrato                 int     `json:"idContrato"`
	NroContratacion            int64   `json:"nroContratacion"`
	DesContratacion            string  `json:"desContratacion"`
	IDObjetoContrato           int     `json:"idObjetoContrato"`
	NomObjetoContrato          string  `json:"nomObjetoContrato"`
	DesObjetoContrato          string  `json:"desObjetoContrato"`
	NomEtapaContratacion       string  `json:"nomEtapaContratacion"`
	FecIniCotizacion           string  `json:"fecIniCotizacion"`
	FecFinCotizacion           string  `json:"fecFinCotizacion"`
	Cotizar                    bool    `json:"cotizar"`
	IDEstadoContrato           int     `json:"idEstadoContrato"`
	NomEstadoContrato          string  `json:"nomEstadoContrato"`
	FecPublica                 string  `json:"fecPublica"`
	IDTipoCotizacion           int     `json:"idTipoCotizacion"`
	IDCotizacion               *int    `json:"idCotizacion"`
	IDEstadoCotiza             *int    `json:"idEstadoCotiza"`
	NomEstadoCotiza            *string `json:"nomEstadoCotiza"`
	NomEntidad                 string  `json:"nomEntidad"`
	NumSubsanacionesTotal      int     `json:"numSubsanacionesTotal"`
	NumSubsanacionesPendientes int     `json:"numSubsanacionesPendientes"`
	FecLimiteSubsanaMax        *string `json:"fecLimiteSubsanaMax"`
}

type SearchResponsePageable struct {
	PageNumber    int `json:"pageNumber"`
	PageSize      int `json:"pageSize"`
	TotalElements int `json:"totalElements"`
}
