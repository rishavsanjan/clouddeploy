
import { useQuery } from "@tanstack/react-query";
import { serviceService } from "@/services/service.service";

export function useApplicationServices(applicationId: string) {
  return useQuery({
    queryKey: ["applications", applicationId, "services"],
    queryFn: () => serviceService.getServices(applicationId),
    enabled: !!applicationId,
  });
}
