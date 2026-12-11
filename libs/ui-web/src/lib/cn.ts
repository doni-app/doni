import { light } from "@doni/tokens";
import { type ClassValue, clsx } from "clsx";
import { extendTailwindMerge } from "tailwind-merge";

// O tailwind-merge resolve conflitos de classe: cn("px-4", "px-2") vira "px-2".
// Ele precisa conhecer os nomes do Doni. Sem isto, acharia que `text-b1` (tamanho)
// e `text-tx` (cor) são a mesma coisa e jogaria uma fora. Os nomes vêm dos tokens.
const names = (group: object) => Object.keys(group);

const twMerge = extendTailwindMerge({
	extend: {
		theme: {
			text: names(light.text),
			font: names(light.font),
			spacing: names(light.spacing),
			radius: names(light.radius),
			shadow: names(light.shadow),
			ease: names(light.ease),
		},
	},
});

/** Junta classes (como o clsx) e resolve conflitos do Tailwind. O mesmo `cn` do shadcn/ui. */
export function cn(...inputs: ClassValue[]): string {
	return twMerge(clsx(inputs));
}
