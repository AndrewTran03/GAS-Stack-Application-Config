import { Injectable } from "@angular/core";
import { map, Observable } from "rxjs";

import { SpaceRow, SpaceRowPayload } from "../models/space-grid.model";
import { HTTPService } from "../services/api.service";

@Injectable({
  providedIn: "root"
})
export class SpaceGridService {
  private readonly baseEndpoint = "/api/v1/space-grid";

  constructor(private readonly httpService: HTTPService) {}

  getSpaceRows(): Observable<SpaceRow[]> {
    return this.httpService.get<SpaceRow[]>(`${this.baseEndpoint}/`).pipe(
      map((res) => res.response),
      map((items) =>
        items.map((item) => ({
          ...item,
          date: new Date(item.date)
        }))
      )
    );
  }

  getSpaceRowById(id: string): Observable<SpaceRow> {
    return this.httpService
      .get<SpaceRow>(`${this.baseEndpoint}/${encodeURIComponent(id)}`)
      .pipe(
        map((res) => res.response),
        map((item) => ({
          ...item,
          date: new Date(item.date)
        }))
      );
  }

  createSpaceRow(payload: SpaceRowPayload): Observable<SpaceRow> {
    return this.httpService
      .post<SpaceRow>(`${this.baseEndpoint}/`, payload)
      .pipe(
        map((res) => res.response),
        map((item) => ({
          ...item,
          date: new Date(item.date)
        }))
      );
  }

  updateSpaceRow(id: string, payload: SpaceRowPayload): Observable<SpaceRow> {
    return this.httpService
      .put<SpaceRow>(`${this.baseEndpoint}/${encodeURIComponent(id)}`, payload)
      .pipe(
        map((res) => res.response),
        map((item) => ({
          ...item,
          date: new Date(item.date)
        }))
      );
  }

  deleteSpaceRow(id: string): Observable<null> {
    return this.httpService
      .delete<null>(`${this.baseEndpoint}/${encodeURIComponent(id)}`)
      .pipe(map((res) => res.response));
  }
}
