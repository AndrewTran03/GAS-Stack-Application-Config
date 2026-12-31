import { Injectable } from "@angular/core";
import { map, Observable } from "rxjs";

import { Product, ProductPayload } from "../models/product.model";
import { HTTPService } from "../services/api.service";

@Injectable({
  providedIn: "root"
})
export class ProductService {
  private readonly baseEndpoint = "/api/v1/products";

  constructor(private readonly httpService: HTTPService) {}

  getProducts(): Observable<Product[]> {
    return this.httpService.get<Product[]>(`${this.baseEndpoint}/`).pipe(
      map((res) => res.response),
      map((items) =>
        items.map((item) => ({
          ...item,
          createdAt: new Date(item.createdAt),
          lastUpdatedAt: new Date(item.lastUpdatedAt)
        }))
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
        }))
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
        }))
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
        }))
      );
  }

  deleteProduct(id: string): Observable<null> {
    return this.httpService
      .delete<null>(`${this.baseEndpoint}/${encodeURIComponent(id)}`)
      .pipe(map((res) => res.response));
  }
}
