export interface BehavioralQA {
  question: string;
  answer: string;
}

export interface Profile {
  id: string;
  full_name: string;
  email: string;
  phone: string;
  location: string;
  linkedin_url: string;
  github_url: string;
  blog_url: string;
  cv_text?: string;
  linkedin_text: string;
  behavioral_qa: BehavioralQA[];
  behavioral_md: string;
  summary: string;
  created_at: string;
  updated_at: string;
}

export interface ProfileInput {
  full_name: string;
  email: string;
  phone: string;
  location: string;
  linkedin_url: string;
  github_url: string;
  blog_url: string;
  linkedin_text: string;
  behavioral_qa: BehavioralQA[];
  behavioral_md: string;
}

export type SessionStatus = "pending" | "generating" | "ready" | "failed";

export interface SessionListItem {
  id: string;
  title: string;
  jd_source: "text" | "url";
  jd_url: string;
  status: SessionStatus;
  error?: string;
  created_at: string;
  updated_at: string;
}

export interface ParsedJD {
  company: string;
  role: string;
  location: string | null;
  employment_type: string | null;
  seniority: string | null;
  summary: string;
  responsibilities: string[];
  requirements: string[];
  nice_to_have: string[];
  stack: string[];
  compensation: string | null;
  benefits: string[];
}

export interface InterviewQuestion {
  q: string;
  hint: string;
}

export interface InterviewQuestions {
  theory: InterviewQuestion[];
  handson: InterviewQuestion[];
  scenario: InterviewQuestion[];
}

export interface MatchedCriterion {
  criterion: string;
  evidence: string;
}

export interface MissingCriterion {
  criterion: string;
  severity: "high" | "medium" | "low";
}

export interface MatchAnalysis {
  score: number;
  yoe: { required: string | null; candidate: string | null; met: boolean };
  matched_criteria: MatchedCriterion[];
  missing_criteria: MissingCriterion[];
  keyword_tags: string[];
  breakdown: { yoe_score: number; requirements_score: number; keywords_score: number };
  summary: string;
}

export interface Session extends SessionListItem {
  jd_raw_text: string;
  jd_parsed: ParsedJD | null;
  jd_summary_md: string;
  cv_latex: string;
  cover_letter_md: string;
  interview_questions: InterviewQuestions | null;
  match_score: number;
  match_analysis: MatchAnalysis | null;
}

export interface ChatMessage {
  id: string;
  session_id: string;
  role: "user" | "assistant";
  content: string;
  created_at: string;
}
