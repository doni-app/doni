import { mergeProps } from "@base-ui/react/merge-props";
import { useRender } from "@base-ui/react/use-render";
import { cva, type VariantProps } from "class-variance-authority";
import { cn } from "../../lib/cn";

export const textVariants = cva("", {
	variants: {
		variant: {
			/** Números grandes. */
			d1: "font-display text-d1 text-tx",
			d2: "font-display text-d2 text-tx",
			d3: "font-display text-d3 text-tx",
			/** Texto corrido. */
			b1: "font-body text-b1 text-tx",
			b2: "font-body text-b2 text-tx2",
			b3: "font-body text-b3 text-tx3",
			/** Sobretítulo, em maiúsculas. */
			eb: "font-body text-eb text-tx3 uppercase",
			/** Valores, códigos de recibo e CNPJ. */
			mono: "font-mono text-mono text-tx tabular-nums",
		},
	},
	defaultVariants: { variant: "b1" },
});

type Variant = NonNullable<VariantProps<typeof textVariants>["variant"]>;

const PARAGRAPHS = new Set<Variant>(["b1", "b2", "b3"]);

export type TextProps = useRender.ComponentProps<"p"> &
	VariantProps<typeof textVariants>;

/**
 * Texto do Doni. b1, b2 e b3 viram `<p>`; os outros, `<span>`.
 * Para outra tag, use `render`: `<Text render={<li />}>`.
 */
export function Text({ variant, className, render, ...props }: TextProps) {
	const v = variant ?? "b1";
	return useRender({
		defaultTagName: PARAGRAPHS.has(v) ? "p" : "span",
		render,
		props: mergeProps<"p">(
			{ className: cn(textVariants({ variant: v }), className) },
			props,
		),
		state: { slot: "text", variant: v },
	});
}
