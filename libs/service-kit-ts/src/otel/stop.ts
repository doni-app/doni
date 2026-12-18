// Liga o startTelemetry, que roda antes de tudo pelo --import, ao desligamento
// do startService. Fica num arquivo sem imports para o kit do Nest não carregar
// o OpenTelemetry.

let stop: () => Promise<void> = async () => {};

/** O startTelemetry guarda aqui como enviar o que falta e parar. */
export function setTelemetryStop(fn: () => Promise<void>): void {
	stop = fn;
}

/** Envia os spans e as métricas que faltam. Sem telemetria, não faz nada. */
export function stopTelemetry(): Promise<void> {
	return stop();
}
