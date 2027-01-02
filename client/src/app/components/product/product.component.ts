import {
  Component,
  computed,
  inject,
  OnDestroy,
  OnInit,
  signal
} from "@angular/core";
import { MatButtonModule } from "@angular/material/button";
import { MatDialog, MatDialogModule } from "@angular/material/dialog";
import { MatFormFieldModule } from "@angular/material/form-field";
import { MatInputModule } from "@angular/material/input";
import { MatSelectModule } from "@angular/material/select";
import { AgGridAngular } from "ag-grid-angular";
import {
  ColDef,
  GetRowIdParams,
  GridReadyEvent,
  themeQuartz
} from "ag-grid-community";
import { Subscription } from "rxjs";

import {
  Category,
  Product,
  PRODUCT_CATEGORIES,
  ProductPayload
} from "../../shared/models/product.model";
import { ProductService } from "../../shared/services/product.service";
import { Optional } from "../../shared/types";
import { registerAgGridModules } from "../../shared/utils/ag-grid";
import { matDialogStyleProperties } from "../../shared/utils/dialog-properties.types";
import {
  ProductDialogComponent,
  ProductDialogData
} from "../product-dialog/product-dialog.component";
import {
  ProductActionsCellComponent,
  ProductActionsCellParams
} from "./product-actions-cell.component";

type CategoryFilter = Category | "ALL";

@Component({
  selector: "app-product",
  imports: [
    AgGridAngular,
    MatButtonModule,
    MatDialogModule,
    MatFormFieldModule,
    MatInputModule,
    MatSelectModule
  ],
  templateUrl: "./product.component.html",
  styleUrl: "./product.component.css"
})
export class ProductComponent implements OnInit, OnDestroy {
  private readonly dialog = inject(MatDialog);
  private readonly subscriptions: Subscription[] = [];
  protected readonly products = signal<Product[]>([]);
  protected readonly searchQuery = signal("");
  protected readonly selectedCategory = signal<CategoryFilter>("ALL");
  protected readonly isLoading = signal(false);
  protected readonly errorMessage = signal<Optional<string>>(null);
  protected readonly categories = PRODUCT_CATEGORIES;
  protected readonly gridTheme = themeQuartz;
  protected readonly paginationPageSizeSelector = [10, 20, 50, 100];

  protected readonly filteredProducts = computed(() => {
    const category = this.selectedCategory();
    const items = this.products();
    if (category === "ALL") {
      return items;
    }
    return items.filter((item) => item.category === category);
  });

  protected readonly defaultColDef: ColDef<Product> = {
    sortable: true,
    filter: true,
    resizable: true,
    editable: false
  };

  protected readonly colDefs: ColDef<Product>[] = [
    {
      field: "id",
      headerName: "ID",
      width: 130
    },
    {
      field: "name",
      headerName: "Product Name",
      flex: 1.5,
      minWidth: 180
    },
    {
      field: "category",
      headerName: "Category",
      width: 140
    },
    {
      field: "price",
      headerName: "Price",
      valueFormatter: (params) =>
        typeof params.value === "number" ? `$${params.value.toFixed(2)}` : "",
      width: 120
    },
    {
      field: "isPerishable",
      headerName: "Perishable",
      cellDataType: "boolean",
      valueFormatter: (params) => (params.value ? "Yes" : "No"),
      width: 125
    },
    {
      field: "createdAt",
      headerName: "Created At",
      valueFormatter: (params) => this.formatTimestamp(params.value),
      width: 190
    },
    {
      field: "lastUpdatedAt",
      headerName: "Last Updated",
      valueFormatter: (params) => this.formatTimestamp(params.value),
      width: 190
    },
    {
      headerName: "Actions",
      colId: "actions",
      sortable: false,
      filter: false,
      width: 110,
      cellRenderer: ProductActionsCellComponent,
      cellRendererParams: (): Pick<
        ProductActionsCellParams,
        "onEdit" | "onDelete"
      > => ({
        onEdit: (product) => this.openEditDialog(product),
        onDelete: (product) => this.deleteProduct(product)
      })
    }
  ];

  protected readonly getRowId = (params: GetRowIdParams<Product>): string =>
    params.data.id;

  constructor(private readonly productService: ProductService) {
    registerAgGridModules();
  }

  ngOnInit() {
    this.loadProducts();
  }

  ngOnDestroy() {
    for (const subscription of this.subscriptions) {
      subscription.unsubscribe();
    }
  }

  onGridReady(e: GridReadyEvent) {
    console.log(e.type);
  }

  loadProducts() {
    this.isLoading.set(true);
    this.errorMessage.set(null);

    const sub = this.productService.getProducts().subscribe({
      next: (items) => {
        this.products.set(items);
        this.isLoading.set(false);
      },
      error: (error: unknown) => {
        this.errorMessage.set(this.toErrorMessage(error));
        this.isLoading.set(false);
      }
    });
    this.subscriptions.push(sub);
  }

  openCreateDialog() {
    const dialogSub = this.openProductDialog({ mode: "create" }).subscribe(
      (payload) => {
        if (payload == null) {
          return;
        }

        this.errorMessage.set(null);
        const sub = this.productService.createProduct(payload).subscribe({
          next: (created) => {
            this.products.update((items) => [...items, created]);
          },
          error: (error: unknown) => {
            this.errorMessage.set(this.toErrorMessage(error));
          }
        });
        this.subscriptions.push(sub);
      }
    );
    this.subscriptions.push(dialogSub);
  }

  openEditDialog(product: Product) {
    const sub = this.openProductDialog({ mode: "edit", product }).subscribe(
      (payload) => {
        if (payload == null) {
          return;
        }

        this.saveProductUpdate(product.id, payload);
      }
    );
    this.subscriptions.push(sub);
  }

  private openProductDialog(dialogData: ProductDialogData) {
    const dialogRef = this.dialog.open<
      ProductDialogComponent,
      ProductDialogData,
      ProductPayload
    >(ProductDialogComponent, {
      disableClose: true,
      ...matDialogStyleProperties,
      data: {
        ...dialogData
      }
    });

    return dialogRef.afterClosed();
  }

  deleteProduct(product: Product) {
    this.errorMessage.set(null);

    const sub = this.productService.deleteProduct(product.id).subscribe({
      next: () => {
        this.products.update((items) =>
          items.filter((item) => item.id !== product.id)
        );
      },
      error: (error: unknown) => {
        this.errorMessage.set(this.toErrorMessage(error));
      }
    });
    this.subscriptions.push(sub);
  }

  onSearchInput(event: Event) {
    const target = event.target as HTMLInputElement;
    this.searchQuery.set(target.value);
  }

  dismissError() {
    this.errorMessage.set(null);
  }

  private saveProductUpdate(id: string, payload: ProductPayload) {
    this.errorMessage.set(null);

    const sub = this.productService.updateProduct(id, payload).subscribe({
      next: (updated) => {
        this.products.update((items) =>
          items.map((item) => (item.id === updated.id ? updated : item))
        );
      },
      error: (error: unknown) => {
        this.errorMessage.set(this.toErrorMessage(error));
      }
    });
    this.subscriptions.push(sub);
  }

  private formatTimestamp(value: unknown): string {
    if (value instanceof Date && !Number.isNaN(value.getTime())) {
      return value.toLocaleString();
    }
    return "";
  }

  private toErrorMessage(error: unknown): string {
    if (error instanceof Error) {
      return error.message;
    }
    return "An unexpected error occurred.";
  }
}
