/** A hora atual. Nos testes, um relógio parado. */
export interface Clock {
	now(): Date;
}
