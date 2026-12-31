import { Component } from "@angular/core";
import { MatButtonModule } from "@angular/material/button";
import { MatIconModule } from "@angular/material/icon";
import { ICellRendererAngularComp } from "ag-grid-angular";
import { ICellRendererParams } from "ag-grid-community";

import { Product } from "../../shared/models/product.model";
import { Optional } from "../../shared/types";

export type ProductActionsCellParams = ICellRendererParams<Product> & {
  onEdit: (product: Product) => unknown;
  onDelete: (product: Product) => unknown;
};

@Component({
  selector: "app-product-actions-cell",
  imports: [MatButtonModule, MatIconModule],
  template: `
    <div class="flex h-full items-center gap-1">
      <button
        aria-label="Edit product"
        color="primary"
        mat-icon-button
        type="button"
        (click)="handleEdit()"
      >
        <mat-icon class="text-orange-400!">edit</mat-icon>
      </button>
      <button
        aria-label="Delete product"
        color="warn"
        mat-icon-button
        type="button"
        (click)="handleDelete()"
      >
        <mat-icon class="text-red-500!">delete</mat-icon>
      </button>
    </div>
  `
})
export class ProductActionsCellComponent implements ICellRendererAngularComp {
  private params: Optional<ProductActionsCellParams> = null;

  agInit(params: ProductActionsCellParams) {
    this.params = params;
  }

  refresh(params: ProductActionsCellParams): boolean {
    this.params = params;
    return true;
  }

  handleEdit() {
    if (this.params?.data != null) {
      this.params.onEdit(this.params.data);
    }
  }

  handleDelete() {
    if (this.params?.data != null) {
      this.params.onDelete(this.params.data);
    }
  }
}
