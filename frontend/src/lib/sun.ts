/** Where the light stands over a window's top edge in the Eclipse style, in percent from its left: at the left at six in the morning, at the
 *  right at six in the evening, and back again through the night. It keeps clear of the round corners. */
export function sunAt(time: Date): number {
  const hours = (time.getHours() + time.getMinutes() / 60 + 18) % 24; // since six in the morning
  const across = hours <= 12 ? hours / 12 : 2 - hours / 12;
  return Math.round(18 + 64 * across);
}
