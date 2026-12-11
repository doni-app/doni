import { cva, type VariantProps } from "class-variance-authority";
import type { TextProps as RNTextProps } from "react-native";
import { Text as CssText } from "react-native-css/components/Text";
import { cn } from "../../lib/cn";
import { type Surface, useSurface } from "../../lib/surface";

export const textVariants = cva("", {
	variants: {
		variant: {
			/** Números grandes. */
			d1: "font-display text-d1",
			d2: "font-display text-d2",
			d3: "font-display text-d3",
			/** Texto corrido. */
			b1: "font-body text-b1",
			b2: "font-body text-b2",
			b3: "font-body text-b3",
			/** Sobretítulo, em maiúsculas. */
			eb: "font-body text-eb uppercase",
			/** Valores, códigos de recibo e CNPJ. */
			mono: "font-mono text-mono tabular-nums",
		},
	},
	defaultVariants: { variant: "b1" },
});

type Variant = NonNullable<VariantProps<typeof textVariants>["variant"]>;

/** A cor de cada variante em cada fundo. Sobre petróleo e ipê, usa a tinta da cor. */
const COLORS: Record<Surface, Record<"main" | "muted", string>> = {
	default: { main: "text-tx", muted: "text-tx3" },
	pet: { main: "text-pet-ink", muted: "text-pet-ink/80" },
	ipe: { main: "text-ipe-ink", muted: "text-ipe-ink/85" },
};
const SECONDARY: Record<Surface, string> = {
	default: "text-tx2",
	pet: "text-pet-ink/80",
	ipe: "text-ipe-ink/85",
};

export function textColor(variant: Variant, surface: Surface): string {
	if (variant === "b2") return SECONDARY[surface];
	if (variant === "b3" || variant === "eb") return COLORS[surface].muted;
	return COLORS[surface].main;
}

export type TextProps = RNTextProps &
	VariantProps<typeof textVariants> & { className?: string };

/** Texto do Doni. A cor segue o fundo em que está (veja Card). */
export function Text({ variant, className, ...props }: TextProps) {
	const v = variant ?? "b1";
	const surface = useSurface();
	return (
		<CssText
			className={cn(
				textVariants({ variant: v }),
				textColor(v, surface),
				className,
			)}
			{...props}
		/>
	);
}
