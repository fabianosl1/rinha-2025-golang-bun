package handler

import "github.com/valyala/fasthttp"

func PurgeDatabase(ctx *fasthttp.RequestCtx) {
	paymentService.PurgePayments()
	ctx.SetStatusCode(fasthttp.StatusNoContent)
}
