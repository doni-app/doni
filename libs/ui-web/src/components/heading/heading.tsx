import { mergeProps } from "@base-ui/react/merge-props";
import { useRender } from "@base-ui/react/use-render";
import { cva } from "class-variance-authority";
import { cn } from "../../lib/cn";

export const headingVariants = cva("font-display text-balance text-tx", {
	variants: {
		variant: {
			/** Título da tela. */
			h1: "text-h1",
			/** Título de seção. */
			h2: "text-h2",
			/** Título de item. */
			h3: "text-h3",
		},
	},
	defaultVariants: { variant: "h2" },
});

type Level = 1 | 2 | 3 | 4 | 5 | 6;
type Variant = "h1" | "h2" | "h3";

export type HeadingProps = useRender.ComponentProps<"h2"> & {
	/** O nível no documento (h1 a h6). Define a tag e, se não houver `variant`, o tamanho. */
	level?: Level;
	/** O tamanho, quando ele não segue o nível. */
	variant?: Variant;
};

const variantFor = (level: Level): Variant =>
	level === 1 ? "h1" : level === 2 ? "h2" : "h3";

/** Título. O nível (estrutura) e o tamanho (visual) podem ser diferentes. */
export function Heading({
	level = 2,
	variant,
	className,
	render,
	...props
}: HeadingProps) {
	const v = variant ?? variantFor(level);
	return useRender({
		defaultTagName: `h${level}`,
		render,
		props: mergeProps<"h2">(
			{ className: cn(headingVariants({ variant: v }), className) },
			props,
		),
		state: { slot: "heading", variant: v },
	});
}
