import type { Priority } from '../../types'

export const priorityClass: Record<Priority, string> = {
  undefined: 'priority-undefined', low: 'priority-low', normal: 'priority-normal', high: 'priority-high', critical: 'priority-critical',
}
