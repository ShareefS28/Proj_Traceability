export const FARM_TRANSITIONS: Record<string, string[]> = {
  draft: ['pending_verification'],
  pending_verification: ['approved', 'draft'],
  approved: ['active'],
  active: ['young_rubber', 'mature_rubber', 'non_rubber', 'suspended'],
  young_rubber: ['mature_rubber', 'suspended'],
  mature_rubber: ['active', 'suspended', 'non_rubber'],
  suspended: ['active'],
  non_rubber: ['archived'],
  archived: [],
}

export function allowedTransitions(status: string): string[] {
  return FARM_TRANSITIONS[status] ?? []
}

export const NEEDS_APPROVAL = new Set(['approved', 'archived'])
