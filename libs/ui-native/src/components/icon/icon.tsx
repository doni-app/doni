import type { LucideIcon, LucideProps } from "lucide-react-native";
import { useMemo } from "react";
import { styled } from "react-native-css";

export type IconProps = Omit<LucideProps, "size"> & {
	/** O ícone do Lucide, por exemplo `Heart`. */
	icon: LucideIcon;
	/** Tamanho em px. Os do design system: 16, 20, 24, 28 e 32. */
	size?: 16 | 20 | 24 | 28 | 32;
	/** Nome lido pelo leitor de tela. Sem ele, o ícone é só enfeite e fica escondido. */
	label?: string;
	/** Classes do Tailwind. A cor vem de `text-*`, por exemplo `text-pet`. */
	className?: string;
};

/**
 * Ícone do Lucide com o traço do Doni (1,8).
 *
 * No celular, o ícone não herda a cor do texto: passe a cor em `className` (`text-pet`).
 */
export function Icon({
	icon,
	size = 24,
	label,
	strokeWidth = 1.8,
	className,
	...props
}: IconProps) {
	// `styled` liga o className ao componente; no celular, a cor do CSS vira a prop `color`.
	// useMemo: cria o componente uma vez por ícone, e não a cada render.
	const Glyph = useMemo(
		() =>
			styled(icon, {
				className: { target: "style", nativeStyleMapping: { color: "color" } },
			}),
		[icon],
	);
	return (
		<Glyph
			className={className}
			size={size}
			strokeWidth={strokeWidth}
			role={label ? "img" : undefined}
			aria-label={label}
			aria-hidden={label ? undefined : true}
			{...props}
		/>
	);
}
