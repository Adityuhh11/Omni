const pen = document.createElement("canvas").getContext("2d")!;

/** How wide words are in an element's own type. */
export function widthOf(element: HTMLElement, words: string): number {
  const style = getComputedStyle(element);
  pen.font = `${style.fontWeight} ${style.fontSize} ${style.fontFamily}`;
  return pen.measureText(words).width;
}

/** Where the caret stands in a field typed to its end: at the start while it is empty, at the field's end once the words run past it. */
export function caretAt(input: HTMLInputElement | undefined, text: string): number {
  return input && text ? Math.min(widthOf(input, text), input.clientWidth) : 0;
}
