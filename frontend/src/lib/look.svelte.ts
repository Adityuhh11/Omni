import { currentLook, onLook } from "./theme";

/** The style the page wears, for the components that draw something different in each (a waiting sign, a digit); colours and corners
 *  need no script, they are tokens (theme.css, styles/). */
export const look = $state({ style: currentLook().Style });

onLook((next) => (look.style = next.Style));
