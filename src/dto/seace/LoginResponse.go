package seace

type LoginResponse struct {
	Mensaje      string `json:"mensaje"`
	Respuesta    bool   `json:"respuesta"`
	Token        string `json:"token"`
	RefreshToken string `json:"refreshToken"`
}
