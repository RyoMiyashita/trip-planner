export interface User {
  id: number;
  name: string;
  email: string;
  created_at: string;
}

export interface Plan {
  id: number;
  title: string;
  description?: string;
  destination?: string;
  start_date?: string;
  end_date?: string;
  budget?: number;
  visibility: "public" | "private" | "limited";
  owner_id: number;
  owner: User;
  created_at: string;
  updated_at: string;
}

export interface GroupMember {
  user_id: number;
  user: User;
  role: "owner" | "member";
  joined_at: string;
}

export interface Group {
  id: number;
  name: string;
  description?: string;
  plan_id?: number;
  plan?: Plan;
  owner_id: number;
  members: GroupMember[];
  created_at: string;
}

export type PlanActivityCategory =
  | "transport"
  | "sightseeing"
  | "meal"
  | "accommodation"
  | "activity"
  | "shopping"
  | "other";

export interface PlanActivity {
  id: number;
  plan_id: number;
  date: string;
  start_time?: string;
  end_time?: string;
  title: string;
  description?: string;
  location?: string;
  category: PlanActivityCategory;
  sort_order: number;
  estimated_cost?: number;
  memo?: string;
  created_by: number;
  created_at: string;
  updated_at: string;
}

export interface ScheduleItem {
  id: number;
  group_id: number;
  title: string;
  description?: string;
  location?: string;
  start_time: string;
  end_time?: string;
  type: "transport" | "accommodation" | "activity" | "meal" | "other";
  created_by: number;
  created_at: string;
}

// A plan that is not saved yet, built in the chat on /plans/new.
export interface PlanDraftActivity {
  /** 1 is the first day of the trip. */
  day: number;
  start_time?: string;
  end_time?: string;
  title: string;
  description?: string;
  location?: string;
  category: PlanActivityCategory;
  estimated_cost?: number;
  memo?: string;
}

export interface PlanDraft {
  title: string;
  description?: string;
  destination?: string;
  start_date?: string;
  end_date?: string;
  budget?: number;
  activities: PlanDraftActivity[];
}

export interface PlanDraftChatMessage {
  role: "user" | "assistant";
  content: string;
}

export interface PlanDraftChatResponse {
  reply: string;
  draft?: PlanDraft;
}
