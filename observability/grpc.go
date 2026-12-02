package observability

import (
	"context"
	"time"

	"github.com/opentracing/opentracing-go"
	"github.com/opentracing/opentracing-go/ext"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

func (o *Obs) UnaryServerInterceptor() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		start := time.Now()

		var opts []opentracing.StartSpanOption
		if md, ok := metadata.FromIncomingContext(ctx); ok {
			if wireCtx, err := o.Tracer.Extract(opentracing.TextMap, mdCarrier(md)); err == nil {
				opts = append(opts, opentracing.ChildOf(wireCtx))
			}
		}
		span := o.Tracer.StartSpan(info.FullMethod, opts...)
		ext.SpanKindRPCServer.Set(span)
		ext.Component.Set(span, "gRPC")

		resp, err := handler(opentracing.ContextWithSpan(ctx, span), req)

		o.finishGRPC(span, "server", info.FullMethod, err, time.Since(start))
		return resp, err
	}
}

func (o *Obs) UnaryClientInterceptor() grpc.UnaryClientInterceptor {
	return func(ctx context.Context, method string, req, reply any, cc *grpc.ClientConn, invoker grpc.UnaryInvoker, callOpts ...grpc.CallOption) error {
		start := time.Now()

		var opts []opentracing.StartSpanOption
		if parent := opentracing.SpanFromContext(ctx); parent != nil {
			opts = append(opts, opentracing.ChildOf(parent.Context()))
		}
		span := o.Tracer.StartSpan(method, opts...)
		ext.SpanKindRPCClient.Set(span)
		ext.Component.Set(span, "gRPC")

		md, ok := metadata.FromOutgoingContext(ctx)
		if ok {
			md = md.Copy()
		} else {
			md = metadata.New(nil)
		}
		_ = o.Tracer.Inject(span.Context(), opentracing.TextMap, mdCarrier(md))

		err := invoker(metadata.NewOutgoingContext(ctx, md), method, req, reply, cc, callOpts...)

		o.finishGRPC(span, "client", method, err, time.Since(start))
		return err
	}
}

func (o *Obs) finishGRPC(span opentracing.Span, side, method string, err error, elapsed time.Duration) {
	code := status.Code(err)
	if code != codes.OK {
		ext.Error.Set(span, true)
	}
	tid := traceID(span)
	span.Finish()

	o.Scope.Tagged(map[string]string{
		"method": method, "code": code.String(),
	}).Counter("grpc_" + side + "_requests_total").Inc(1)
	o.Scope.Tagged(map[string]string{
		"method": method,
	}).Timer("grpc_" + side + "_duration").Record(elapsed)

	o.Logger.Info("llamada grpc",
		zap.String("side", side),
		zap.String("method", method),
		zap.String("code", code.String()),
		zap.Float64("duration_ms", float64(elapsed.Microseconds())/1000),
		zap.String("trace_id", tid),
	)
}
