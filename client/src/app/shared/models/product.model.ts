export const MIN_PRODUCT_PRICE = 0;

export const PRODUCT_CATEGORIES = [
  "FRUIT",
  "VEGETABLE",
  "GRAIN",
  "DAIRY",
  "MISC."
] as const;

export type Category = (typeof PRODUCT_CATEGORIES)[number];

export type Product = {
  id: string;
  name: string;
  price: number;
  isPerishable: boolean;
  createdAt: Date;
  lastUpdatedAt: Date;
  category: Category;
};

export type ProductPayload = Omit<
  Product,
  "id" | "createdAt" | "lastUpdatedAt"
>;

export const DEFAULT_PRODUCT: Product = {
  id: "",
  name: "",
  price: 0,
  isPerishable: false,
  createdAt: new Date(0),
  lastUpdatedAt: new Date(0),
  category: "MISC."
};
