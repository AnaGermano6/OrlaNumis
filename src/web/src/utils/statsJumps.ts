// The parts of a statistics' tab that its shortcuts lead to: each marks
// itself with data-jump="decades", and is named stats.jump.decades.
// (Not the distribution, highlights and condition: just under the shortcuts.)
export const JUMP_PARTS = [
  'completion', 'decades', 'systems', 'themes', 'eras', 'periods', 'rulers', 'heatMap', 'metals',
] as const

export type JumpPart = (typeof JUMP_PARTS)[number]

export function isJumpPart(value: string | undefined): value is JumpPart {
  return (JUMP_PARTS as readonly string[]).includes(value ?? '')
}
