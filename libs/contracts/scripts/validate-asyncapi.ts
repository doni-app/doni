// Valida o asyncapi.yaml com o parser oficial do AsyncAPI (o mesmo que o CLI usa por dentro).
// Falha se houver erro; avisos e dicas só aparecem na saída.
import { readFileSync } from "node:fs";
import { DiagnosticSeverity, Parser } from "@asyncapi/parser";

const file = new URL("../asyncapi.yaml", import.meta.url);
const { document, diagnostics } = await new Parser().parse(
	readFileSync(file, "utf8"),
);

for (const d of diagnostics) {
	const where = d.path.length > 0 ? ` (${d.path.join(".")})` : "";
	console.log(`${DiagnosticSeverity[d.severity]}: ${d.message}${where}`);
}

const errors = diagnostics.filter(
	(d) => d.severity === DiagnosticSeverity.Error,
);
if (!document || errors.length > 0) {
	console.error("asyncapi.yaml inválido.");
	process.exit(1);
}
console.log("asyncapi.yaml válido.");
