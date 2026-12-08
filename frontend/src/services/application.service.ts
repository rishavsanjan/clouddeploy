import api from "@/lib/axios";

export interface Application {
  id: string;
  name: string;
  repository_url: string;
  branch: string;
  namespace: string;
  created_at?: string;
}

export interface CreateApplicationPayload {
  name: string;
  repository_url: string;
  branch: string;
}

interface ApplicationsResponse {
  applications: Application[];
}

interface ApplicationResponse {
  message?: string;
  application: Application;
}

export const getApplications = async (): Promise<Application[]> => {
  const response = await api.get<ApplicationsResponse>("/apps");

  return response.data.applications;
};

export const createApplication = async (
  payload: CreateApplicationPayload
): Promise<ApplicationResponse> => {
  const response = await api.post<ApplicationResponse>(
    "/apps",
    payload
  );

  return response.data;
};

export const getApplication = async (
  id: string
): Promise<Application> => {
  const response = await api.get<ApplicationResponse>(
    `/apps/${id}`
  );

  return response.data.application;
};

export const deleteApplication = async (id: string) => {
  const response = await api.delete(`/apps/${id}`);

  return response.data;
};