// Normalizes errors thrown by Wails bound calls. The Go side marshals
// {code, field, message} into the error's `cause`.

export interface AppError {
  code: string;
  field?: string;
  message: string;
}

export function toAppError(e: unknown): AppError {
  const err = e as { cause?: unknown; message?: string } | undefined;
  let cause = err?.cause;
  if (typeof cause === "string") {
    try {
      cause = JSON.parse(cause);
    } catch {
      /* keep as is */
    }
  }
  if (cause && typeof cause === "object" && "code" in cause) {
    const c = cause as AppError;
    return { code: c.code, field: c.field, message: c.message };
  }
  return { code: "internal", message: err?.message || "Erro inesperado." };
}
