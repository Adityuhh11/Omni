import { currentLook, onLook } from "./theme";

/** The style the page wears, for the components that draw something different in each (a waiting sign, a digit); colours and corners
 *  need no script, they are tokens (theme.css, styles/). */
const ringWidth = () => parseFloat(getComputedStyle(document.documentElement).getPropertyValue("--ring")) || 0;

export const look = $state({ style: currentLook().Style, /** px of metal round a card */ ring: ringWidth() });

onLook((next) => {
  look.style = next.Style;
  look.ring = ringWidth();
});
