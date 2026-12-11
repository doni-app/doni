// Gera dist/theme.css (Tailwind 4) e dist/tokens.js (+ .d.ts) a partir dos JSON em tokens/.
//
// O Style Dictionary lê os JSON no formato DTCG, confere e resolve as referências
// ("{palette.areia.30}" vira a cor). Rodamos uma vez por modo e montamos os arquivos aqui:
//
//   light  = primitive + semantic
//   dark   = light com as cores de modes/dark.json por cima
//   simple = light com os tamanhos de modes/simple.json por cima
//
// No CSS, o claro vai no @theme e os modos viram classes (.dark, .simple), que podem se somar.
// Só os tokens semânticos saem; a paleta bruta fica de fora de propósito.

import { mkdir, writeFile } from "node:fs/promises";
import StyleDictionary from "style-dictionary";
import type { TransformedToken } from "style-dictionary/types";

const MODES = {
	light: [],
	dark: ["tokens/modes/dark.json"],
	simple: ["tokens/modes/simple.json"],
} as const;

type Mode = keyof typeof MODES;

/** Grupos que viram tokens públicos. O nome do grupo é o "namespace" do Tailwind 4. */
const PUBLIC_GROUPS = new Set([
	"color",
	"font",
	"text",
	"spacing",
	"radius",
	"duration",
	"ease",
	"shadow",
]);

type Dimension = { value: number; unit: "px" | "rem" };
type Color = {
	colorSpace: string;
	components: number[];
	alpha?: number;
	hex?: string;
};
type Typography = {
	fontFamily: string[];
	fontSize: Dimension;
	fontWeight: number;
	lineHeight: number;
	letterSpacing: Dimension;
};
type Shadow = {
	color: Color;
	offsetX: Dimension;
	offsetY: Dimension;
	blur: Dimension;
	spread: Dimension;
};

async function loadTokens(mode: Mode): Promise<TransformedToken[]> {
	const overrides = MODES[mode];
	const sd = new StyleDictionary({
		// "include" é a base; "source" fica por cima e marca os tokens com isSource = true.
		include:
			overrides.length > 0
				? ["tokens/primitive/*.json", "tokens/semantic/*.json"]
				: ["tokens/primitive/*.json"],
		source: overrides.length > 0 ? [...overrides] : ["tokens/semantic/*.json"],
		// Sem transforms: queremos os valores DTCG resolvidos, e convertemos aqui.
		platforms: { raw: { transforms: [] } },
		log: { verbosity: "verbose", warnings: "error" },
	});
	const { allTokens } = await sd.getPlatformTokens("raw");
	return allTokens.filter(
		(t) => t.isSource && PUBLIC_GROUPS.has(t.path[0] ?? ""),
	);
}

// ---------- conversões ----------

const rem = (d: Dimension) =>
	d.unit === "rem"
		? `${d.value}rem`
		: d.value === 0
			? "0"
			: `${d.value / 16}rem`;
const px = (d: Dimension) => (d.unit === "px" ? d.value : d.value * 16);

function hex(c: Color): string {
	const [r, g, b] = c.components.map((v) =>
		Math.round(v * 255)
			.toString(16)
			.padStart(2, "0"),
	);
	const alpha =
		c.alpha === undefined || c.alpha === 1
			? ""
			: Math.round(c.alpha * 255)
					.toString(16)
					.padStart(2, "0");
	return `#${r}${g}${b}${alpha}`;
}

const fontStack = (families: string[]) =>
	families.map((f) => (/^[a-z-]+$/.test(f) ? f : `"${f}"`)).join(", ");

const shadowCss = (s: Shadow) =>
	`${rem(s.offsetX)} ${rem(s.offsetY)} ${rem(s.blur)} ${rem(s.spread)} ${hex(s.color)}`;

/** Uma linha CSS (ou mais, no caso da tipografia) por token. */
function cssLines(t: TransformedToken): string[] {
	const name = `--${t.path.join("-")}`;
	const v = t.$value;
	switch (t.$type) {
		case "color":
			return [`${name}: ${hex(v)};`];
		case "fontFamily":
			return [`${name}: ${fontStack(v)};`];
		case "dimension":
			return [`${name}: ${rem(v)};`];
		case "duration":
			return [`${name}: ${v.value}${v.unit};`];
		case "cubicBezier":
			return [`${name}: cubic-bezier(${v.join(", ")});`];
		case "shadow":
			return [`${name}: ${shadowCss(v)};`];
		case "typography": {
			const ty = v as Typography;
			// O Tailwind 4 lê estas "subvariáveis" e aplica tudo junto em `text-h1`.
			return [
				`${name}: ${rem(ty.fontSize)};`,
				`${name}--line-height: ${ty.lineHeight};`,
				`${name}--letter-spacing: ${rem(ty.letterSpacing)};`,
				`${name}--font-weight: ${ty.fontWeight};`,
			];
		}
		default:
			throw new Error(
				`Tipo sem conversão para CSS: ${t.$type} (${t.path.join(".")})`,
			);
	}
}

/** Valor para JavaScript (app): números em px e ms, cores em hex. */
function jsValue(t: TransformedToken): unknown {
	const v = t.$value;
	switch (t.$type) {
		case "color":
			return hex(v);
		case "fontFamily":
			return v;
		case "dimension":
			return px(v);
		case "duration":
			return v.unit === "s" ? v.value * 1000 : v.value;
		case "cubicBezier":
			return v;
		case "shadow":
			return shadowCss(v).replace(
				/(-?[\d.]+)rem/g,
				(_, n) => `${Number(n) * 16}px`,
			);
		case "typography": {
			const ty = v as Typography;
			return {
				fontFamily: ty.fontFamily,
				fontSize: px(ty.fontSize),
				fontWeight: ty.fontWeight,
				lineHeight: ty.lineHeight,
				letterSpacing: px(ty.letterSpacing),
			};
		}
		default:
			throw new Error(
				`Tipo sem conversão para JS: ${t.$type} (${t.path.join(".")})`,
			);
	}
}

// ---------- arquivos ----------

type Tree = { [key: string]: Tree | unknown };

function toTree(tokens: TransformedToken[]): Tree {
	const tree: Tree = {};
	for (const t of tokens) {
		let node = tree;
		for (const key of t.path.slice(0, -1)) {
			node[key] ??= {};
			node = node[key] as Tree;
		}
		node[t.path.at(-1) as string] = jsValue(t);
	}
	return tree;
}

/** Junta o tema escuro por cima do claro, para o app ter um tema completo. */
function merge(base: Tree, over: Tree): Tree {
	const out: Tree = structuredClone(base);
	for (const [k, v] of Object.entries(over)) {
		const isGroup =
			typeof v === "object" &&
			v !== null &&
			!Array.isArray(v) &&
			!("fontSize" in v);
		out[k] = isGroup ? merge((out[k] ?? {}) as Tree, v as Tree) : v;
	}
	return out;
}

function typeOf(value: unknown, indent: string): string {
	if (Array.isArray(value))
		return typeof value[0] === "number"
			? "readonly number[]"
			: "readonly string[]";
	if (typeof value === "object" && value !== null) {
		const inner = Object.entries(value)
			.map(
				([k, v]) =>
					`${indent}\treadonly ${/^[a-z]\w*$/i.test(k) ? k : JSON.stringify(k)}: ${typeOf(v, `${indent}\t`)};`,
			)
			.join("\n");
		return `{\n${inner}\n${indent}}`;
	}
	return typeof value;
}

const HEADER =
	"Gerado por @doni/tokens (src/build.ts). Não edite: mude os JSON em tokens/.";

async function main() {
	const light = await loadTokens("light");
	const dark = await loadTokens("dark");
	const simple = await loadTokens("simple");

	const block = (tokens: TransformedToken[]) =>
		tokens
			.flatMap(cssLines)
			.map((l) => `\t${l}`)
			.join("\n");
	const durations = light.filter((t) => t.$type === "duration");

	const css = `/* ${HEADER} */

/* Tema claro. "static" faz o Tailwind emitir todas as variáveis, mesmo as não usadas,
   para os modos abaixo poderem trocá-las. As cores padrão do Tailwind saem: só valem as do Doni. */
@theme static {
	--color-*: initial;
	--default-font-family: var(--font-body);
	--default-mono-font-family: var(--font-mono);
${block(light)}
}

/* Tema escuro (o "modo rua" do entregador). */
.dark {
	color-scheme: dark;
${block(dark)}
}

/* Modo simples: alvos e textos maiores. Soma com .dark. */
.simple {
${block(simple)}
}

/* "Reduzir movimento": tudo desliga. */
@media (prefers-reduced-motion: reduce) {
	:root {
${durations.map((t) => `\t\t--${t.path.join("-")}: 0ms;`).join("\n")}
	}
}
`;

	const lightTree = toTree(light);
	const themes = {
		light: lightTree,
		dark: merge(lightTree, toTree(dark)),
		simple: toTree(simple),
	};

	const js = `// ${HEADER}

/** Tema claro, completo. */
export const light = ${JSON.stringify(themes.light, null, "\t")};

/** Tema escuro (o "modo rua" do entregador), completo. */
export const dark = ${JSON.stringify(themes.dark, null, "\t")};

/** Modo simples: só o que muda. Aplique por cima de light ou dark. */
export const simple = ${JSON.stringify(themes.simple, null, "\t")};
`;

	const dts = `// ${HEADER}

export type Theme = ${typeOf(themes.light, "")};

export type SimpleOverrides = ${typeOf(themes.simple, "")};

/** Tema claro, completo. Números em px (tamanhos) e ms (durações). */
export declare const light: Theme;

/** Tema escuro (o "modo rua" do entregador), completo. */
export declare const dark: Theme;

/** Modo simples: só o que muda. Aplique por cima de light ou dark. */
export declare const simple: SimpleOverrides;
`;

	await mkdir("dist", { recursive: true });
	await Promise.all([
		writeFile("dist/theme.css", css),
		writeFile("dist/tokens.js", js),
		writeFile("dist/tokens.d.ts", dts),
	]);
	console.log(
		`tokens: ${light.length} no tema claro, ${dark.length} no tema escuro, ${simple.length} no modo simples`,
	);
}

await main();
