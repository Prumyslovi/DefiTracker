// Время исчезновения модального окна согласовано с общими стилями.
export function modalExitDelay(){return window.matchMedia('(prefers-reduced-motion: reduce)').matches?0:300}
