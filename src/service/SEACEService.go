package service

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"

	"github.com/ruiborda/go-service-common/dto"
	"seace-matcher/src/dto/seace"
)

type SEACEService struct{}

func NewSEACEService() *SEACEService {
	return &SEACEService{}
}

func (s *SEACEService) Login(request *seace.LoginRequest) *dto.Response[*seace.LoginResponse] {
	const url = "https://prod6.seace.gob.pe/v1/s8uit-services/seguridadproveedor/seguridad/validausuariornp"

	jsonData, err := json.Marshal(request)
	if err != nil {
		slog.Error("Error al serializar JSON", "error", err)
		return dto.ResponseBuilder[*seace.LoginResponse](http.StatusInternalServerError, nil).
			SetMessage("Error al serializar JSON")
	}

	req, err := http.NewRequest(http.MethodPost, url, bytes.NewBuffer(jsonData))
	if err != nil {
		slog.Error("Error al crear la solicitud HTTP", "error", err)
		return dto.ResponseBuilder[*seace.LoginResponse](http.StatusInternalServerError, nil).
			SetMessage("Error al crear la solicitud HTTP")
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return dto.ResponseBuilder[*seace.LoginResponse](http.StatusInternalServerError, nil).
			SetMessage("Error al ejecutar la solicitud HTTP")
	}
	defer func(Body io.ReadCloser) {
		err := Body.Close()
		if err != nil {
			slog.Error("Error al cerrar el cuerpo de la respuesta", "error", err)
		} else {
			slog.Info("Cuerpo de la respuesta cerrado correctamente")
		}
	}(resp.Body)

	var buf bytes.Buffer
	bodyResp := &seace.LoginResponse{}
	if err := json.NewDecoder(io.TeeReader(resp.Body, &buf)).Decode(bodyResp); err != nil {
		return dto.ResponseBuilder[*seace.LoginResponse](resp.StatusCode, nil).
			SetMessage("Error al deserializar la respuesta JSON")
	}

	return dto.ResponseBuilder[*seace.LoginResponse](resp.StatusCode, bodyResp).
		SetMessage("Solicitud exitosa")
}

// buscador en ingles
func (s *SEACEService) Search(request *seace.SearchRequest) *dto.Response[*seace.SearchResponse] {
	baseURL := "https://prod6.seace.gob.pe/v1/s8uit-services/contratacion/contrataciones/buscador"

	params := url.Values{}
	params.Add("anio", fmt.Sprintf("%d", request.Year))
	params.Add("ruc", request.RUC)
	params.Add("cotizaciones_enviadas", fmt.Sprintf("%t", request.QuotesSent))
	params.Add("invitaciones_por_cotizar", fmt.Sprintf("%t", request.InvitationsPendingQuote))
	params.Add("lista_estado_contrato", fmt.Sprintf("%d", request.ContractStatusList))
	params.Add("orden", fmt.Sprintf("%d", request.Order))
	params.Add("page", fmt.Sprintf("%d", request.Page))
	params.Add("page_size", fmt.Sprintf("%d", request.PageSize))

	fullURL := fmt.Sprintf("%s?%s", baseURL, params.Encode())

	req, err := http.NewRequest(http.MethodGet, fullURL, nil)
	if err != nil {
		slog.Error("Error al crear la solicitud HTTP", "error", err)
		return dto.ResponseBuilder[*seace.SearchResponse](http.StatusInternalServerError, nil).
			SetMessage("Error al crear la solicitud HTTP")
	}

	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", request.HEADErAuthorizationToken))
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return dto.ResponseBuilder[*seace.SearchResponse](http.StatusInternalServerError, nil).
			SetMessage("Error al ejecutar la solicitud HTTP")
	}

	defer func(Body io.ReadCloser) {
		err := Body.Close()
		if err != nil {
			slog.Error("Error al cerrar el cuerpo de la respuesta", "error", err)
		} else {
			slog.Info("Cuerpo de la respuesta cerrado correctamente")
		}
	}(resp.Body)
	var buf bytes.Buffer
	bodyResp := &seace.SearchResponse{}
	if err := json.NewDecoder(io.TeeReader(resp.Body, &buf)).Decode(bodyResp); err != nil {
		slog.Error("Error al deserializar la respuesta JSON", "error", err)
		return dto.ResponseBuilder[*seace.SearchResponse](resp.StatusCode, nil).
			SetMessage("Error al deserializar la respuesta JSON")
	}
	return dto.ResponseBuilder[*seace.SearchResponse](resp.StatusCode, bodyResp).
		SetMessage("Solicitud exitosa")
}
