import { createContext, useContext } from "react";

/**
 * A cor do fundo em que um texto está. No celular, a cor do texto não passa do pai
 * para o filho (não existe herança de CSS), então o Card avisa os textos por contexto.
 */
export type Surface = "default" | "pet" | "ipe";

export const SurfaceContext = createContext<Surface>("default");

export const useSurface = () => useContext(SurfaceContext);
