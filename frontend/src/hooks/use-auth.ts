"use client";

import { useMutation } from "@tanstack/react-query";
import {
  loginUser,
  registerUser,
} from "@/services/auth.service";

export function useRegister() {
  return useMutation({
    mutationFn: registerUser,
  });
}

export function useLogin() {
  return useMutation({
    mutationFn: loginUser,

    onSuccess: (data) => {
      if (data.token) {
        localStorage.setItem(
          "clouddeploy_token",
          data.token
        );
      }
    },
  });
}