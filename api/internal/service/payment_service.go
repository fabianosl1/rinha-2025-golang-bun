package service

import (
	"fmt"
	"log"
	"strconv"

	"github.com/go-redis/redis"
)

type Summary struct {
	TotalRequests int     `json:"totalRequests"`
	TotalAmount   float64 `json:"totalAmount"`
}

var sem = make(chan struct{}, 128)

type PaymentService struct {
	redisClient *redis.Client
}

func NewPaymentService(redis *redis.Client) *PaymentService {
	return &PaymentService{
		redisClient: redis,
	}
}

func (s *PaymentService) ProcessPayment(data []byte) {
	sem <- struct{}{}
	defer func() { <-sem }()

	_, err := s.redisClient.XAdd(&redis.XAddArgs{
		Stream: "payment:stream",
		Values: map[string]any{
			"payment": string(data),
		},
	}).Result()

	if err != nil {
		log.Printf("falha ao enviar para stream:%v", err)
	}
}

func (s *PaymentService) PurgePayments() {
	series := []string{
		"payment:default:count",
		"payment:default:amount",
		"payment:fallback:count",
		"payment:fallback:amount",
	}

	pipe := s.redisClient.Pipeline()
	for _, serie := range series {
		pipe.Do("TS.DEL", serie, "-", "+")
	}

	pipe.Exec()
}
func (s *PaymentService) GetSummary(service string, from, to int64) *Summary {
	countKey := fmt.Sprintf("payment:%s:count", service)
	amountKey := fmt.Sprintf("payment:%s:amount", service)

	pipe := s.redisClient.Pipeline()

	cmdCount := pipe.Do("TS.RANGE", countKey, from, to, "AGGREGATION", "SUM", to-from)
	cmdAmount := pipe.Do("TS.RANGE", amountKey, from, to, "AGGREGATION", "SUM", to-from)

	_, err := pipe.Exec()
	if err != nil {
		log.Printf("Erro no pipeline: %v", err)
		return &Summary{TotalRequests: 0, TotalAmount: 0}
	}

	parseBuckets := func(cmd *redis.Cmd) float64 {
		res, err := cmd.Result()
		if err != nil {
			return 0
		}

		buckets, ok := res.([]interface{})
		if !ok || len(buckets) == 0 {
			return 0
		}

		var total float64
		for _, b := range buckets {
			pair, ok := b.([]interface{})
			if !ok || len(pair) < 2 {
				continue
			}

			value, ok := pair[1].(string)
			if !ok {
				continue
			}

			num, err := strconv.ParseFloat(value, 64)
			if err != nil {
				continue
			}

			total += num
		}

		return total
	}

	return &Summary{
		TotalRequests: int(parseBuckets(cmdCount)),
		TotalAmount:   parseBuckets(cmdAmount),
	}
}
