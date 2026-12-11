import { Button as BaseButton } from "@base-ui/react/button";
import { cva, type VariantProps } from "class-variance-authority";
import { cn } from "../../lib/cn";

export const buttonVariants = cva(
	[
		"relative inline-flex shrink-0 items-center justify-center gap-2 whitespace-nowrap rounded-pill border-[1.5px] select-none",
		"transition-[transform,background-color] duration-(--duration-fast) ease-standard active:scale-97",
		"outline-none focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-pet",
		"data-disabled:pointer-events-none data-disabled:opacity-40",
		// Alvo de toque: botões menores que 44 px ganham uma área invisível até 44 px.
		"after:absolute after:inset-x-0 after:top-1/2 after:h-full after:min-h-touch after:-translate-y-1/2",
		"[&_svg]:pointer-events-none [&_svg]:shrink-0",
	],
	{
		variants: {
			variant: {
				/** A ação da tela. Uma só por tela. */
				primary: "border-pet bg-pet text-pet-ink active:bg-pet2",
				/** Doar, e só doar. */
				donate: "border-ipe bg-ipe text-ipe-ink",
				/** O resto. */
				outline: "border-line2 bg-card text-tx",
				ghost: "border-transparent bg-transparent text-pet",
				danger: "border-transparent bg-bad-soft text-bad",
			},
			size: {
				md: "h-control px-5.5 text-control",
				sm: "h-control-sm px-4 text-control-sm",
				xs: "h-control-xs border px-3 text-control-xs",
			},
			fullWidth: {
				true: "w-full",
				false: "",
			},
		},
		defaultVariants: { variant: "outline", size: "md", fullWidth: false },
	},
);

export type ButtonProps = BaseButton.Props &
	VariantProps<typeof buttonVariants>;

/**
 * Botão em pílula. Petróleo é a ação da tela (uma só), ipê é doar (e só doar),
 * contorno para o resto.
 */
export function Button({
	className,
	variant,
	size,
	fullWidth,
	...props
}: ButtonProps) {
	return (
		<BaseButton
			data-slot="button"
			className={cn(buttonVariants({ variant, size, fullWidth }), className)}
			{...props}
		/>
	);
}
