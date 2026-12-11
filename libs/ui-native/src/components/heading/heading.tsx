import { cva } from "class-variance-authority";
import type { TextProps as RNTextProps } from "react-native";
import { Text as CssText } from "react-native-css/components/Text";
import { cn } from "../../lib/cn";
import { useSurface } from "../../lib/surface";

export const headingVariants = cva("font-display", {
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

export type HeadingProps = RNTextProps & {
	/** O nível do título, lido pelo leitor de tela. Se não houver `variant`, define o tamanho. */
	level?: Level;
	/** O tamanho, quando ele não segue o nível. */
	variant?: Variant;
	className?: string;
};

const INK = {
	default: "text-tx",
	pet: "text-pet-ink",
	ipe: "text-ipe-ink",
} as const;

/** Título. O leitor de tela anuncia como título, com o nível. */
export function Heading({
	level = 2,
	variant,
	className,
	...props
}: HeadingProps) {
	const v = variant ?? (level === 1 ? "h1" : level === 2 ? "h2" : "h3");
	return (
		<CssText
			role="heading"
			aria-level={level}
			className={cn(
				headingVariants({ variant: v }),
				INK[useSurface()],
				className,
			)}
			{...props}
		/>
	);
}
