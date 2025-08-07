package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"seace-matcher/src/dto/seace"
	"seace-matcher/src/service"
)

const dataDir = "data"

func main() {
	SEACEUsername := os.Getenv("SEACE_USERNAME")
	SEACEPassword := os.Getenv("SEACE_PASSWORD")
	R2BucketName := os.Getenv("R2_BUCKET_NAME")
	R2AccountId := os.Getenv("R2_ACCOUNT_ID")
	R2AccessKey := os.Getenv("R2_ACCESS_KEY")
	R2SecretKey := os.Getenv("R2_SECRET_KEY")

	timeNow := time.Now()
	oneDayAgo := timeNow.AddDate(0, 0, -1)

	SEACEService := service.NewSEACEService()

	loginResponse := SEACEService.Login(&seace.LoginRequest{
		Username: SEACEUsername,
		Password: SEACEPassword,
	})

	if loginResponse.Status != 200 {
		slog.Error("Error en la respuesta del servicio SEACE",
			"status", loginResponse.Status,
			"message", loginResponse.Message,
		)
		return
	}

	slog.Info("Respuesta del servicio SEACE",
		"mensaje", loginResponse.Body.Mensaje,
		"respuesta", loginResponse.Body.Respuesta,
		"token", loginResponse.Body.Token,
		"refreshToken", loginResponse.Body.RefreshToken,
	)

	var hiring = &[]*seace.SearchResponseContratacion{}
	var hasMore = true
	var pageNumber = 1
	dateToMatch, err := time.Parse("02/01/2006", oneDayAgo.Format("02/01/2006"))
	if err != nil {
		slog.Error("Error al parsear oneDayAgo", "value", oneDayAgo, "error", err)
		return
	}

	for hasMore {
		slog.Info("Realizando búsqueda de contrataciones",
			"year", 2024,
			"ruc", SEACEUsername,
			"quotesSent", false,
			"invitationsPendingQuote", false,
			"contractStatusList", 2,
			"order", 2,
			"pageNumber", pageNumber,
			"pageSize", 100,
			"authorizationToken", loginResponse.Body.Token,
		)

		searchResponse := SEACEService.Search(&seace.SearchRequest{
			Year:                     2024,
			RUC:                      SEACEUsername,
			QuotesSent:               false,
			InvitationsPendingQuote:  false,
			ContractStatusList:       2,
			Order:                    2,
			Page:                     pageNumber,
			PageSize:                 100,
			HEADErAuthorizationToken: loginResponse.Body.Token,
		})
		pageNumber++
		if searchResponse.Status != 200 {
			slog.Error("Error en la búsqueda de contrataciones",
				"status", searchResponse.Status,
				"message", searchResponse.Message,
			)
			return
		}
		slog.Info("Búsqueda de contrataciones exitosa",
			"totalElements", searchResponse.Body.Pageable.TotalElements,
			"pageNumber", searchResponse.Body.Pageable.PageNumber,
			"pageSize", searchResponse.Body.Pageable.PageSize,
		)
		for _, contract := range *searchResponse.Body.Data {
			contractPublishedDate, _ := time.Parse("02/01/2006", contract.FecPublica[:10])
			if contractPublishedDate.Equal(dateToMatch) {
				slog.Info("Contratación encontrada",
					"secuencia", contract.Secuencia,
					"idContrato", contract.IDContrato,
					"nroContratacion", contract.NroContratacion,
					"desContratacion", contract.DesContratacion,
					"fecPublica", contract.FecPublica,
				)
				*hiring = append(*hiring, contract)
			} else if contractPublishedDate.After(dateToMatch) {
				slog.Info("Fecha de publicación posterior a la fecha específica",
					"secuencia", contract.Secuencia,
					"idContrato", contract.IDContrato,
					"nroContratacion", contract.NroContratacion,
					"desContratacion", contract.DesContratacion,
					"fecPublica", contract.FecPublica,
				)
			} else if contractPublishedDate.Before(dateToMatch) {
				slog.Info("Fecha de publicación anterior a la fecha específica",
					"secuencia", contract.Secuencia,
					"idContrato", contract.IDContrato,
					"nroContratacion", contract.NroContratacion,
					"desContratacion", contract.DesContratacion,
					"fecPublica", contract.FecPublica,
				)
				hasMore = false
				break
			} else {
				slog.Error("Fecha de publicación no coincide con la fecha específica",
					"secuencia", contract.Secuencia,
					"idContrato", contract.IDContrato,
					"nroContratacion", contract.NroContratacion,
					"desContratacion", contract.DesContratacion,
					"fecPublica", contract.FecPublica,
				)
			}
		}
		if hasMore {
			slog.Info("Continuando a la siguiente página de resultados")
		} else {
			slog.Info("No hay más resultados o se ha alcanzado la fecha específica")
		}
	}

	searchResultJson, err := json.Marshal(hiring)
	if err != nil {
		slog.Error("Error al serializar JSON", "error", err)
		return
	}

	filename := fmt.Sprintf("%s/%s.json", dataDir, oneDayAgo.Format("2006-01-02"))
	contentType := "application/json"

	cfg, err := config.LoadDefaultConfig(context.TODO(),
		config.WithCredentialsProvider(credentials.NewStaticCredentialsProvider(R2AccessKey, R2SecretKey, "")),
		config.WithRegion("auto"),
	)
	if err != nil {
		slog.Error("Error loading AWS config", "error", err)
		return
	}

	client := s3.NewFromConfig(cfg, func(o *s3.Options) {
		o.BaseEndpoint = aws.String(fmt.Sprintf("https://%s.r2.cloudflarestorage.com", R2AccountId))
	})

	_, err = client.PutObject(context.TODO(), &s3.PutObjectInput{
		Bucket:      &R2BucketName,
		Key:         &filename,
		Body:        bytes.NewReader(searchResultJson),
		ContentType: &contentType,
	})
	if err != nil {
		slog.Error("Error al subir el archivo a R2", "error", err)
		return
	}
	slog.Info("Archivo subido exitosamente a R2",
		"bucket", R2BucketName,
		"filename", filename,
	)
}
