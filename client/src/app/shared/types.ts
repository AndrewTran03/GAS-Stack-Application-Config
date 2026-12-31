export type Prettify<T> = {
  [K in keyof T]: T[K];
} & {};

export type ApiSuccessResponse<TResponse> = {
  response: TResponse;
};

export type ApiResponse<TResponse, TError = string> =
  | { response: TResponse; error?: never }
  | { response?: never; error: TError };

type Car = {
  make: string;
  model: string;
  year: number;
};

export type PrettyCar = Prettify<Car & { color: string }>;

export type PrettyCar2 = Car & { color: string };

export type Res = Prettify<{ res: PrettyCar[] }>;
