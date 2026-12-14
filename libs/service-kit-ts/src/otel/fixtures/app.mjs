// Um "serviço" mínimo para o teste do otel: roda com
// node --import <arquivo que chama startTelemetry> app.mjs
import { trace } from "@opentelemetry/api";
import { pino } from "pino";

const logger = pino({ base: undefined, timestamp: false });

trace.getTracer("fixture").startActiveSpan("work", (span) => {
	logger.info("inside a span");
	span.end();
});
