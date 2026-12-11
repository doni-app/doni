import { mergeProps } from "@base-ui/react/merge-props";
import { useRender } from "@base-ui/react/use-render";
import { cva, type VariantProps } from "class-variance-authority";
import { cn } from "../../lib/cn";

export const cardVariants = cva("flex flex-col rounded-card border", {
	variants: {
		tone: {
			default: "border-line bg-card text-tx",
			sunk: "border-transparent bg-sunk text-tx",
			// Sobre petróleo e ipê, os textos secundários usam a tinta da cor, um pouco mais clara.
			pet: "border-pet bg-pet text-pet-ink **:data-[slot=heading]:text-pet-ink **:data-[slot=text]:text-pet-ink/80",
			ipe: "border-ipe bg-ipe text-ipe-ink **:data-[slot=heading]:text-ipe-ink **:data-[slot=text]:text-ipe-ink/85",
		},
		padding: {
			md: "gap-2.5 p-4",
			sm: "gap-2 px-3.5 py-3",
		},
	},
	defaultVariants: { tone: "default", padding: "md" },
});

export type CardProps = useRender.ComponentProps<"div"> &
	VariantProps<typeof cardVariants>;

/** Card com borda fina, sem sombra. Para outra tag: `<Card render={<article />}>`. */
export function Card({
	tone,
	padding,
	className,
	render,
	...props
}: CardProps) {
	const t = tone ?? "default";
	return useRender({
		defaultTagName: "div",
		render,
		props: mergeProps<"div">(
			{ className: cn(cardVariants({ tone: t, padding }), className) },
			props,
		),
		state: { slot: "card", tone: t },
	});
}
