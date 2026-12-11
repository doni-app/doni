import { cva, type VariantProps } from "class-variance-authority";
import type { ViewProps } from "react-native";
import { View } from "react-native-css/components/View";
import { cn } from "../../lib/cn";
import { SurfaceContext } from "../../lib/surface";

export const cardVariants = cva("rounded-card border", {
	variants: {
		tone: {
			default: "border-line bg-card",
			sunk: "border-transparent bg-sunk",
			pet: "border-pet bg-pet",
			ipe: "border-ipe bg-ipe",
		},
		padding: {
			md: "gap-2.5 p-4",
			sm: "gap-2 px-3.5 py-3",
		},
	},
	defaultVariants: { tone: "default", padding: "md" },
});

export type CardProps = ViewProps &
	VariantProps<typeof cardVariants> & { className?: string };

/** Card com borda fina, sem sombra. Sobre petróleo e ipê, os textos de dentro trocam de cor sozinhos. */
export function Card({ tone, padding, className, ...props }: CardProps) {
	const t = tone ?? "default";
	const surface = t === "pet" || t === "ipe" ? t : "default";
	return (
		<SurfaceContext value={surface}>
			<View
				className={cn(cardVariants({ tone: t, padding }), className)}
				{...props}
			/>
		</SurfaceContext>
	);
}
