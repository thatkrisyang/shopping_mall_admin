package orderservicelogic

import (
	"context"
	"encoding/json"
	"strconv"
	"time"

	"github.com/feihua/zero-admin/rpc/oms/gen/model"
	"github.com/segmentio/kafka-go"
	"github.com/zeromicro/go-zero/core/logx"
)

var orderWriter = &kafka.Writer{
	Addr:     kafka.TCP("kafka:19092"),
	Topic:    "order-events",
	Balancer: &kafka.Hash{}, // same user -> same partition
	Async:    true,          // don't slow down ordering
	Completion: func(_ []kafka.Message, err error) {
		if err != nil {
			logx.Errorf("kafka publish failed: %v", err)
		}
	},
}

func publishOrderCreated(o *model.OmsOrderMain, itemCount int) {
	body, _ := json.Marshal(map[string]any{
		"order_id":   o.ID,
		"user_id":    o.UserID,
		"amount":     o.PayAmount,
		"item_count": itemCount,
		"event_time": time.Now().UTC().Format("2006-01-02 15:04:05.000"),
	})
	err := orderWriter.WriteMessages(context.Background(), kafka.Message{
		Key:   []byte(strconv.FormatInt(o.UserID, 10)),
		Value: body,
	})
	if err != nil {
		logx.Errorf("kafka publish failed: %v", err)
	}
}
