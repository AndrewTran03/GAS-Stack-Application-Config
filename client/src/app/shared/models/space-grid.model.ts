import { WithoutId } from "../types";

export const MIN_MISSION_PRICE = 0;

export type SpaceRow = {
  id: string;
  mission: string;
  company: string;
  location: string;
  date: Date;
  time: string;
  rocket: string;
  price: number;
  successful: boolean;
};

export type SpaceRowPayload = WithoutId<SpaceRow>;
