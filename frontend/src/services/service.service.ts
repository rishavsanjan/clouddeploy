
import api from "@/lib/axios";

export interface ApplicationService {
  id: string;
  application_id: string;
  name: string;
  context_path: string;
  dockerfile_path: string;
  port: number | null;
  replicas: number;
  created_at: string;
}

interface ServicesResponse {
  services: ApplicationService[];
  count: number;
}

export const serviceService = {
  getServices: async (applicationId: string) => {
    const response = await api.get<ServicesResponse>(
      `/apps/${applicationId}/services`
    );

    return response.data;
  },
};
