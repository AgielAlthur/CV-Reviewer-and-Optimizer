export interface Breakdown {
  impact: number;
  skillsMatch: number;
  experienceRelevance: number;
  clarity: number;
  atsFriendliness: number;
  structureLength: number;
}

export interface ActionableItem {
  section: string;
  issue: string;
  suggestion: string;
  exampleRewrite?: string;
}

export interface JDAlignment {
  matchedKeywords: string[];
  missingKeywords: string[];
  coverage: number;
}

export interface DeterministicSignals {
  pageCount: number;
  wordCount: number;
  bulletCount: number;
  quantifiedBulletRatio: number;
  strongActionVerbRatio: number;
  suspectedMultiColumn: boolean;
  detectedSections: string[];
  piiFlags: string[] | null;
  hasEmail: boolean;
  hasPhone: boolean;
  hasLinkedIn: boolean;
  hasStreetAddress: boolean;
}

export interface Review {
  id: string;
  createdAt: string;
  role: string;
  level: string;
  overallScore: number;
  verdict: string;
  breakdown: Breakdown;
  strengths: string[];
  weaknesses: string[];
  actionableFeedback: ActionableItem[];
  jdAlignment?: JDAlignment;
  jdAlignmentNotes?: string;
  deterministicSignals: DeterministicSignals;
}

export const ROLES = ['SWE', 'DevOps-SRE', 'Data-ML', 'Security', 'PM-Tech'] as const;
export const LEVELS = ['Junior', 'Mid', 'Senior', 'Staff'] as const;
export type Role = typeof ROLES[number];
export type Level = typeof LEVELS[number];
