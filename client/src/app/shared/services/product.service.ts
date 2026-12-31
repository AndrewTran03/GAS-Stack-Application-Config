import { Injectable } from "@angular/core";
import { map, Observable, tap } from "rxjs";

import { LoggerService } from "../logging/logging.service";
import { LogField } from "../logging/logging.types";
import { Product, ProductPayload } from "../models/product.model";
import { HTTPService } from "../services/api.service";

@Injectable({
  providedIn: "root"
})
export class ProductService {
  private readonly baseEndpoint = "/api/v1/products";

  constructor(
    private readonly httpService: HTTPService,
    private readonly loggerService: LoggerService
  ) {}

  getProducts(): Observable<Product[]> {
    return this.httpService.get<Product[]>(`${this.baseEndpoint}/`).pipe(
      map((res) => res.response),
      map((items) =>
        items.map((item) => ({
          ...item,
          createdAt: new Date(item.createdAt),
          lastUpdatedAt: new Date(item.lastUpdatedAt)
        }))
      ),
      tap((items) =>
        this.loggerService.debug(
          "Fetched products",
          LogField.int("count", items.length),
          LogField.array("products", items)
        )
      )
    );
  }

  getProductById(id: string): Observable<Product> {
    return this.httpService
      .get<Product>(`${this.baseEndpoint}/${encodeURIComponent(id)}`)
      .pipe(
        map((res) => res.response),
        map((item) => ({
          ...item,
          createdAt: new Date(item.createdAt),
          lastUpdatedAt: new Date(item.lastUpdatedAt)
        })),
        tap((item) =>
          this.loggerService.debug(
            "Fetched product",
            LogField.string("id", id),
            LogField.object("product", item)
          )
        )
      );
  }

  createProduct(payload: ProductPayload): Observable<Product> {
    return this.httpService
      .post<Product>(`${this.baseEndpoint}/`, payload)
      .pipe(
        map((res) => res.response),
        map((item) => ({
          ...item,
          createdAt: new Date(item.createdAt),
          lastUpdatedAt: new Date(item.lastUpdatedAt)
        })),
        tap((item) =>
          this.loggerService.info(
            "Created product",
            LogField.object("product", item)
          )
        )
      );
  }

  updateProduct(id: string, payload: ProductPayload): Observable<Product> {
    return this.httpService
      .put<Product>(`${this.baseEndpoint}/${encodeURIComponent(id)}`, payload)
      .pipe(
        map((res) => res.response),
        map((item) => ({
          ...item,
          createdAt: new Date(item.createdAt),
          lastUpdatedAt: new Date(item.lastUpdatedAt)
        })),
        tap((item) =>
          this.loggerService.info(
            "Updated product",
            LogField.string("id", id),
            LogField.object("product", item)
          )
        )
      );
  }

  deleteProduct(id: string): Observable<null> {
    return this.httpService
      .delete<null>(`${this.baseEndpoint}/${encodeURIComponent(id)}`)
      .pipe(map((res) => res.response));
  }
}
