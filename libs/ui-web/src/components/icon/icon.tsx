import type { LucideIcon, LucideProps } from "lucide-react";

export type IconProps = Omit<LucideProps, "ref" | "size"> & {
	/** O ícone do Lucide, por exemplo `Heart`. */
	icon: LucideIcon;
	/** Tamanho em px. Os do design system: 16, 20, 24, 28 e 32. */
	size?: 16 | 20 | 24 | 28 | 32;
	/** Nome lido pelo leitor de tela. Sem ele, o ícone é só enfeite e fica escondido. */
	label?: string;
};

/**
 * Ícone do Lucide com o traço do Doni (1,8). Herda a cor do texto.
 *
 * Ícone sozinho não explica nada: perto de uma palavra, deixe sem `label`.
 * Num botão só com ícone, dê o `label`.
 */
export function Icon({
	icon: Glyph,
	size = 24,
	label,
	strokeWidth = 1.8,
	...props
}: IconProps) {
	return (
		<Glyph
			data-slot="icon"
			size={size}
			strokeWidth={strokeWidth}
			aria-hidden={label ? undefined : true}
			aria-label={label}
			role={label ? "img" : undefined}
			focusable="false"
			{...props}
		/>
	);
}
