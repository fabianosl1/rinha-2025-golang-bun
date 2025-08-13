package handler

import (
	"github.com/valyala/fasthttp"
)

func ProcessPayment(ctx *fasthttp.RequestCtx) {
	body := ctx.PostBody()
	go paymentService.ProcessPayment(body)
	ctx.SetStatusCode(fasthttp.StatusNoContent)
}
