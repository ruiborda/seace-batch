package seace

type SearchRequest struct {
	Year                     int    `json:"anio"`
	RUC                      string `json:"ruc"`
	QuotesSent               bool   `json:"cotizaciones_enviadas"`
	InvitationsPendingQuote  bool   `json:"invitaciones_por_cotizar"`
	ContractStatusList       int    `json:"lista_estado_contrato"`
	Order                    int    `json:"orden"`
	Page                     int    `json:"page"`
	PageSize                 int    `json:"page_size"`
	HEADErAuthorizationToken string `json:"-"`
}
