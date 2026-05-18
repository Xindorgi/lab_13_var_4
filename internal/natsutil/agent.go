package natsutil

import (
	"context"

	"github.com/nats-io/nats.go"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/trace"
)

type Agent struct {
	Conn   *nats.Conn
	Tracer trace.Tracer
}

func NewAgent(serviceName, natsURL string) (*Agent, error) {
	nc, err := nats.Connect(natsURL)
	if err != nil {
		return nil, err
	}
	tracer := otel.Tracer(serviceName)
	return &Agent{Conn: nc, Tracer: tracer}, nil
}

func (a *Agent) Publish(ctx context.Context, subject string, data []byte) error {
	msg := nats.NewMsg(subject)
	msg.Data = data
	otel.GetTextMapPropagator().Inject(ctx, propagation.HeaderCarrier(msg.Header))
	return a.Conn.PublishMsg(msg)
}

func (a *Agent) SubscribeMiddleware(subj string, handler func(context.Context, *nats.Msg)) (*nats.Subscription, error) {
	return a.Conn.Subscribe(subj, func(msg *nats.Msg) {
		ctx := otel.GetTextMapPropagator().Extract(context.Background(), propagation.HeaderCarrier(msg.Header))
		spanCtx, span := a.Tracer.Start(ctx, subj)
		defer span.End()
		handler(spanCtx, msg)
	})
}
