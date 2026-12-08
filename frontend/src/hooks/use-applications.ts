"use client";

import {
  useQuery,
  useMutation,
  useQueryClient,
} from "@tanstack/react-query";

import {
  getApplications,
  createApplication,
  deleteApplication,
} from "@/services/application.service";

import type {
  CreateApplicationPayload,
} from "@/services/application.service";

export const applicationKeys = {
  all: ["applications"] as const,

  lists: () => [...applicationKeys.all, "list"] as const,

  details: () => [...applicationKeys.all, "detail"] as const,

  detail: (id: string) =>
    [...applicationKeys.details(), id] as const,
};

export function useApplications(enabled = true) {
  return useQuery({
    queryKey: applicationKeys.lists(),
    queryFn: getApplications,
    enabled,
  });
}

export function useCreateApplication() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (payload: CreateApplicationPayload) =>
      createApplication(payload),

    onSuccess: () => {
      queryClient.invalidateQueries({
        queryKey: applicationKeys.lists(),
      });
    },
  });
}

export function useDeleteApplication() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: deleteApplication,

    onSuccess: () => {
      queryClient.invalidateQueries({
        queryKey: applicationKeys.lists(),
      });
    },
  });
}