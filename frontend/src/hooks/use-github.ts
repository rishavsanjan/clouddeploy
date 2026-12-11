
import { useMutation, useQuery } from "@tanstack/react-query";
import { githubService } from "@/services/github.service";

export function useConnectGitHub() {
  return useMutation({
    mutationFn: githubService.startInstallation,

    onSuccess: (data) => {
      window.location.assign(data.url);
    },
  });
}

export function useGitHubRepositories(enabled = true) {
  return useQuery({
    queryKey: ["github", "repositories"],
    queryFn: githubService.getRepositories,
    enabled,
    retry: false,
  });
}

export function useGitHubBranches(
  owner: string,
  repo: string,
  enabled = true
) {
  return useQuery({
    queryKey: ["github", "branches", owner, repo],
    queryFn: () => githubService.getBranches(owner, repo),
    enabled: enabled && Boolean(owner) && Boolean(repo),
    retry: false,
  });
}
