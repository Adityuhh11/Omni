const pen = document.createElement("canvas").getContext("2d")!;

/** How wide a field's words are (its placeholder's while it is empty), in its own type. */
export function widthOf(input: HTMLInputElement, text: string): number {
  const style = getComputedStyle(input);
  pen.font = `${style.fontWeight} ${style.fontSize} ${style.fontFamily}`;
  return pen.measureText(text || input.placeholder).width;
}
