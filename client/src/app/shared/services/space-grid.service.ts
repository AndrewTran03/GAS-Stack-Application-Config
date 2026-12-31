import { Injectable } from "@angular/core";
import { map, Observable, tap } from "rxjs";

import { LoggerService } from "../logging/logging.service";
import { LogField } from "../logging/logging.types";
import { SpaceRow, SpaceRowPayload } from "../models/space-grid.model";
import { HTTPService } from "../services/api.service";

@Injectable({
  providedIn: "root"
})
export class SpaceGridService {
  private readonly baseEndpoint = "/api/v1/space-grid";

  constructor(
    private readonly httpService: HTTPService,
    private readonly loggerService: LoggerService
  ) {}

  getSpaceRows(): Observable<SpaceRow[]> {
    return this.httpService.get<SpaceRow[]>(`${this.baseEndpoint}/`).pipe(
      map((res) => res.response),
      map((items) =>
        items.map((item) => ({
          ...item,
          date: new Date(item.date)
        }))
      ),
      tap((items) =>
        this.loggerService.debug(
          "Fetched space rows",
          LogField.int("count", items.length),
          LogField.array("rows", items)
        )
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
        })),
        tap((item) =>
          this.loggerService.debug(
            "Fetched space row",
            LogField.string("id", id),
            LogField.object("row", item)
          )
        )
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
        })),
        tap((item) =>
          this.loggerService.info(
            "Created space row",
            LogField.object("row", item)
          )
        )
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
        })),
        tap((item) =>
          this.loggerService.info(
            "Updated space row",
            LogField.string("id", id),
            LogField.object("row", item)
          )
        )
      );
  }

  deleteSpaceRow(id: string): Observable<null> {
    return this.httpService
      .delete<null>(`${this.baseEndpoint}/${encodeURIComponent(id)}`)
      .pipe(map((res) => res.response));
  }
}
