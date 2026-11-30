/** The screens of the setup guide, in order. The folders screen is only visited when file search is on. */
export type Step = "welcome" | "hotkey" | "look" | "models" | "features" | "files" | "done";

const BASE: Step[] = ["welcome", "hotkey", "look", "models", "features"];
const ALL: Step[] = [...BASE, "files", "done"];

/** The screens to walk through, given whether file search is on. */
export function stepsFor(files: boolean): Step[] {
  return files ? ALL : [...BASE, "done"];
}

/** The screen after `step`, or the same one at the end. Placed by the full order, so a screen that left the walk (the folders
 * screen of an install that failed while it showed) still moves on. */
export function after(step: Step, files: boolean): Step {
  const steps = stepsFor(files);
  return steps.find((s) => ALL.indexOf(s) > ALL.indexOf(step)) ?? steps[steps.length - 1];
}

/** The screen before `step`, or the same one at the start. */
export function before(step: Step, files: boolean): Step {
  const steps = stepsFor(files);
  return steps.findLast((s) => ALL.indexOf(s) < ALL.indexOf(step)) ?? steps[0];
}
