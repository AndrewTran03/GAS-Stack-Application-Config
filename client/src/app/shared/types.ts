export type Prettify<T> = {
  [K in keyof T]: T[K];
} & {};

export type ApiSuccessResponse<TResponse> = {
  response: TResponse;
};

export type ApiResponse<TResponse, TError = string> =
  | { response: TResponse; error?: never }
  | { response?: never; error: TError };

export type Optional<T> = T | null;

export type WithoutId<T> = Omit<T, "id">;
