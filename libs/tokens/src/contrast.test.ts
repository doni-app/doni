// O modo simples exige contraste de 4,5:1 ou mais (WCAG AA) em todo texto.
// O modo simples só muda tamanhos; as cores vêm do tema em uso (claro ou escuro).
// Então conferimos as cores dos dois temas.

import { describe, expect, it } from "vitest";
import { dark, light, type Theme } from "../dist/tokens.js";

type ColorName = keyof Theme["color"];

/** Luminância relativa (WCAG 2.2). */
function luminance(hex: string): number {
	const [r, g, b] = [1, 3, 5].map((i) => {
		const c = Number.parseInt(hex.slice(i, i + 2), 16) / 255;
		return c <= 0.04045 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4;
	}) as [number, number, number];
	return 0.2126 * r + 0.7152 * g + 0.0722 * b;
}

function contrast(a: string, b: string): number {
	const [hi, lo] = [luminance(a), luminance(b)].sort((x, y) => y - x) as [
		number,
		number,
	];
	return (hi + 0.05) / (lo + 0.05);
}

/** Cores usadas como texto, sobre o fundo da tela e o card. */
const TEXTS: ColorName[] = [
	"tx",
	"tx2",
	"tx3",
	"pet",
	"ok",
	"warn",
	"bad",
	"info",
];
const CATEGORIES: ColorName[] = ["food", "hyg", "clo", "pix", "care"];
const SURFACES: ColorName[] = ["bg", "card"];

/** Texto sobre fundo colorido: a tinta sobre a cor cheia, e a cor sobre o próprio fundo suave. */
const ON_FILL: [ColorName, ColorName][] = [
	["pet-ink", "pet"],
	["ipe-ink", "ipe"],
	["ipe-ink", "ipe-soft"],
	["pet", "pet-soft"],
	["ok", "ok-soft"],
	["warn", "warn-soft"],
	["bad", "bad-soft"],
	["info", "info-soft"],
];
const CATEGORY_ON_FILL: [ColorName, ColorName][] = CATEGORIES.map((c) => [
	c,
	`${c}-soft` as ColorName,
]);

const pairs = (texts: ColorName[]) =>
	texts.flatMap((t) => SURFACES.map((s) => [t, s] as [ColorName, ColorName]));

const THEMES = [
	{
		name: "claro",
		theme: light,
		pairs: [
			...pairs([...TEXTS, ...CATEGORIES]),
			...ON_FILL,
			...CATEGORY_ON_FILL,
		],
	},
	{ name: "dark", theme: dark, pairs: [...pairs(TEXTS), ...ON_FILL] },
];

describe.each(THEMES)("contraste no tema $name", ({ theme, pairs }) => {
	it.each(pairs)("%s sobre %s tem 4,5:1 ou mais", (text, background) => {
		expect(
			contrast(theme.color[text], theme.color[background]),
		).toBeGreaterThanOrEqual(4.5);
	});
});
