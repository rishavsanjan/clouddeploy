
import api from "@/lib/axios";

export interface GitHubRepository {
  id: number;
  name: string;
  full_name: string;
  private: boolean;
  html_url: string;
  default_branch: string;
}

export interface GitHubBranch {
  name: string;
}

interface GitHubRepositoriesResponse {
  repositories: GitHubRepository[];
  count: number;
}

interface GitHubBranchesResponse {
  branches: GitHubBranch[];
  count: number;
}

interface GitHubInstallResponse {
  url: string;
}

export const githubService = {
  async startInstallation(): Promise<GitHubInstallResponse> {
    const response = await api.post<GitHubInstallResponse>(
      "/github/install"
    );

    return response.data;
  },

  async getRepositories(): Promise<GitHubRepositoriesResponse> {
    const response = await api.get<GitHubRepositoriesResponse>(
      "/github/repositories"
    );

    return response.data;
  },

  async getBranches(
    owner: string,
    repo: string
  ): Promise<GitHubBranchesResponse> {
    const response = await api.get<GitHubBranchesResponse>(
      `/github/repositories/${encodeURIComponent(owner)}/${encodeURIComponent(repo)}/branches`
    );

    return response.data;
  },
};
