package handler

import (
	"encoding/json"
	"log"
	"rinha-backend/internal/service"
	"time"

	"github.com/valyala/fasthttp"
)

type SummaryResponse struct {
	Default  *service.Summary `json:"default"`
	Fallback *service.Summary `json:"fallback"`
}

var paymentService *service.PaymentService

func SetPaymentService(s *service.PaymentService) {
	paymentService = s
}

func SummaryPayments(ctx *fasthttp.RequestCtx) {

	getTs := func(date []byte, fallback int64) int64 {
		ts, err := time.Parse(time.RFC3339Nano, string(date))

		if err != nil {
			log.Print("fallback")
			return fallback
		}

		return ts.UnixMilli()
	}

	from := getTs(ctx.QueryArgs().Peek("from"), 0)
	to := getTs(ctx.QueryArgs().Peek("to"), time.Now().UnixMilli())

	summary := &SummaryResponse{
		Default:  paymentService.GetSummary("default", from, to),
		Fallback: paymentService.GetSummary("fallback", from, to),
	}

	res, err := json.Marshal(summary)
	if err != nil {
		ctx.SetStatusCode(fasthttp.StatusInternalServerError)
		ctx.SetBody([]byte("Erro ao gerar JSON"))
		return
	}

	ctx.SetContentType("application/json")
	ctx.SetStatusCode(fasthttp.StatusOK)
	ctx.SetBody(res)
}
