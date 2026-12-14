import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import api from "@/lib/axios";
import type {
  Plan,
  PlanActivity,
  PlanDraft,
  PlanDraftChatMessage,
  PlanDraftChatResponse,
  Group,
  ScheduleItem,
  User,
} from "@/types/api";

// Auth
export function useMe() {
  return useQuery({
    queryKey: ["me"],
    queryFn: () => api.get<{ user: User }>("/auth/me").then((r) => r.data.user),
    retry: false,
  });
}

// Plans
export function usePlans(page = 1, limit = 12) {
  return useQuery({
    queryKey: ["plans", page, limit],
    queryFn: () =>
      api
        .get<{ plans: Plan[]; total: number; page: number; limit: number }>(
          "/plans",
          {
            params: { page, limit, visibility: "public" },
          },
        )
        .then((r) => r.data),
  });
}

export function usePlan(id: number) {
  return useQuery({
    queryKey: ["plan", id],
    queryFn: () =>
      api.get<{ plan: Plan }>(`/plans/${id}`).then((r) => r.data.plan),
    enabled: !!id,
  });
}

export function useCreatePlan() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (data: Partial<Plan>) =>
      api.post<{ plan: Plan }>("/plans", data).then((r) => r.data.plan),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["plans"] }),
  });
}

export function useUpdatePlan(id: number) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (data: Partial<Plan>) =>
      api.put<{ plan: Plan }>(`/plans/${id}`, data).then((r) => r.data.plan),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ["plans"] });
      qc.invalidateQueries({ queryKey: ["plan", id] });
    },
  });
}

export function useDeletePlan() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (id: number) => api.delete(`/plans/${id}`),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["plans"] }),
  });
}

export function useClonePlan() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (id: number) =>
      api.post<{ plan: Plan }>(`/plans/${id}/clone`).then((r) => r.data.plan),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["plans"] }),
  });
}

// Plan Activities
export function usePlanActivities(planId: number, date?: string) {
  return useQuery({
    queryKey: ["planActivities", planId, date],
    queryFn: () =>
      api
        .get<{ activities: PlanActivity[] }>(
          `/plans/${planId}/activities`,
          date ? { params: { date } } : undefined,
        )
        .then((r) => r.data.activities),
    enabled: !!planId,
  });
}

export function useCreatePlanActivity(planId: number) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (
      data: Omit<
        PlanActivity,
        "id" | "plan_id" | "created_by" | "created_at" | "updated_at"
      >,
    ) =>
      api
        .post<{ activity: PlanActivity }>(`/plans/${planId}/activities`, data)
        .then((r) => r.data.activity),
    onSuccess: () =>
      qc.invalidateQueries({ queryKey: ["planActivities", planId] }),
  });
}

export function useUpdatePlanActivity(planId: number) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({
      activityId,
      data,
    }: {
      activityId: number;
      data: Partial<PlanActivity>;
    }) =>
      api
        .put<{ activity: PlanActivity }>(
          `/plans/${planId}/activities/${activityId}`,
          data,
        )
        .then((r) => r.data.activity),
    onSuccess: () =>
      qc.invalidateQueries({ queryKey: ["planActivities", planId] }),
  });
}

export function useDeletePlanActivity(planId: number) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (activityId: number) =>
      api.delete(`/plans/${planId}/activities/${activityId}`),
    onSuccess: () =>
      qc.invalidateQueries({ queryKey: ["planActivities", planId] }),
  });
}

// Groups
export function useGroups() {
  return useQuery({
    queryKey: ["groups"],
    queryFn: () =>
      api.get<{ groups: Group[] }>("/groups").then((r) => r.data.groups),
  });
}

export function useGroup(id: number) {
  return useQuery({
    queryKey: ["group", id],
    queryFn: () =>
      api.get<{ group: Group }>(`/groups/${id}`).then((r) => r.data.group),
    enabled: !!id,
  });
}

export function useCreateGroup() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (data: {
      name: string;
      description?: string;
      plan_id?: number;
    }) => api.post<{ group: Group }>("/groups", data).then((r) => r.data.group),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["groups"] }),
  });
}

export function useInviteMember(groupId: number) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (email: string) =>
      api.post(`/groups/${groupId}/members`, { email }).then((r) => r.data),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["group", groupId] }),
  });
}

export function useRemoveMember(groupId: number) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (userId: number) =>
      api.delete(`/groups/${groupId}/members/${userId}`),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["group", groupId] }),
  });
}

// Schedule
export function useSchedule(groupId: number) {
  return useQuery({
    queryKey: ["schedule", groupId],
    queryFn: () =>
      api
        .get<{ items: ScheduleItem[] }>(`/groups/${groupId}/schedule`)
        .then((r) => r.data.items),
    enabled: !!groupId,
  });
}

export function useCreateScheduleItem(groupId: number) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (
      data: Omit<ScheduleItem, "id" | "group_id" | "created_by" | "created_at">,
    ) =>
      api
        .post<{ item: ScheduleItem }>(`/groups/${groupId}/schedule`, data)
        .then((r) => r.data.item),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["schedule", groupId] }),
  });
}

export function useDeleteScheduleItem(groupId: number) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (itemId: number) =>
      api.delete(`/groups/${groupId}/schedule/${itemId}`),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["schedule", groupId] }),
  });
}

// Plan drafts (chat based plan creation)
export function useChatPlanDraft() {
  return useMutation({
    mutationFn: (data: {
      messages: PlanDraftChatMessage[];
      draft?: PlanDraft;
    }) =>
      api
        .post<PlanDraftChatResponse>("/plan-drafts/chat", data)
        .then((r) => r.data),
  });
}

export function useCommitPlanDraft() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (data: { draft: PlanDraft; visibility: Plan["visibility"] }) =>
      api
        .post<{ plan: Plan }>("/plan-drafts/commit", data)
        .then((r) => r.data.plan),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["plans"] }),
  });
}
