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
  type ColDef,
  type FindChangedEvent,
  type GetRowIdParams,
  type GridReadyEvent,
  type RowClickedEvent,
  themeQuartz
} from "ag-grid-community";
import { Subscription } from "rxjs";

import {
  SpaceRow,
  SpaceRowPayload
} from "../../shared/models/space-grid.model";
import { SpaceGridService } from "../../shared/services/space-grid.service";
import { Optional } from "../../shared/types";
import { registerAgGridModules } from "../../shared/utils/ag-grid";
import { matDialogStyleProperties } from "../../shared/utils/dialog-properties.types";
import {
  SpaceGridDialogComponent,
  SpaceGridDialogData
} from "../space-grid-dialog/space-grid-dialog.component";
import {
  SpaceGridActionsCellComponent,
  SpaceGridActionsCellParams
} from "./space-grid-actions-cell.component";
import {
  UserDetailsModalComponent,
  UserDialogData
} from "./user-modal.component";

type OutcomeFilter = "ALL" | "SUCCESS" | "FAILED";

@Component({
  selector: "app-space-grid",
  imports: [
    AgGridAngular,
    MatButtonModule,
    MatDialogModule,
    MatFormFieldModule,
    MatInputModule,
    MatSelectModule
  ],
  templateUrl: "./space-grid.component.html",
  styleUrl: "./space-grid.component.css"
})
export class SpaceGridComponent implements OnInit, OnDestroy {
  private readonly dialog = inject(MatDialog);
  private readonly subscriptions: Subscription[] = [];
  protected readonly rowData = signal<SpaceRow[]>([]);
  protected readonly searchQuery = signal("");
  protected readonly outcomeFilter = signal<OutcomeFilter>("ALL");
  protected readonly isLoading = signal(false);
  protected readonly errorMessage = signal<Optional<string>>(null);
  protected readonly gridTheme = themeQuartz;
  protected readonly paginationPageSizeSelector = [10, 20, 50, 100];
  private readonly colData: Optional<Subscription> = null;

  protected readonly filteredRows = computed(() => {
    const filter = this.outcomeFilter();
    const rows = this.rowData();
    if (filter === "ALL") {
      return rows;
    }
    const shouldMatchSuccess = filter === "SUCCESS";
    return rows.filter((row) => row.successful === shouldMatchSuccess);
  });

  protected readonly defaultColDef: ColDef<SpaceRow> = {
    sortable: true,
    filter: true,
    resizable: true,
    editable: false
  };

  protected readonly colDefs: ColDef<SpaceRow>[] = [
    {
      field: "id",
      headerName: "ID",
      width: 120
    },
    {
      field: "mission",
      headerName: "Mission",
      flex: 1.3,
      minWidth: 160
    },
    {
      field: "company",
      headerName: "Company",
      width: 130
    },
    {
      field: "rocket",
      headerName: "Rocket",
      width: 130
    },
    {
      field: "location",
      headerName: "Location",
      flex: 1.4,
      minWidth: 180
    },
    {
      field: "date",
      headerName: "Date",
      valueFormatter: (params) => this.formatDate(params.value),
      width: 130
    },
    {
      field: "time",
      headerName: "Time",
      width: 135
    },
    {
      field: "price",
      headerName: "Cost",
      valueFormatter: (params) =>
        typeof params.value === "number"
          ? `$${params.value.toLocaleString()}`
          : "",
      width: 145
    },
    {
      field: "successful",
      headerName: "Successful",
      cellDataType: "boolean",
      width: 120
    },
    {
      headerName: "Actions",
      colId: "actions",
      sortable: false,
      filter: false,
      width: 110,
      cellRenderer: SpaceGridActionsCellComponent,
      cellRendererParams: (): Pick<
        SpaceGridActionsCellParams,
        "onEdit" | "onDelete"
      > => ({
        onEdit: (row) => this.openEditDialog(row),
        onDelete: (row) => this.deleteSpaceRow(row)
      })
    }
  ];

  protected readonly getRowId = (params: GetRowIdParams<SpaceRow>): string =>
    params.data.id;

  constructor(private readonly spaceGridService: SpaceGridService) {
    registerAgGridModules();
  }

  ngOnInit() {
    this.loadSpaceRows();
  }

  ngOnDestroy() {
    for (const subscription of this.subscriptions) {
      subscription.unsubscribe();
    }
  }

  loadSpaceRows() {
    this.isLoading.set(true);
    this.errorMessage.set(null);

    const sub = this.spaceGridService.getSpaceRows().subscribe({
      next: (rows) => {
        this.rowData.set(rows);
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
    const dialogSub = this.openSpaceGridDialog({ mode: "create" }).subscribe(
      (payload) => {
        if (payload == null) {
          return;
        }

        this.errorMessage.set(null);
        const sub = this.spaceGridService.createSpaceRow(payload).subscribe({
          next: (created) => {
            this.rowData.update((rows) => [...rows, created]);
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

  openEditDialog(row: SpaceRow) {
    const dialogSub = this.openSpaceGridDialog({ mode: "edit", row }).subscribe(
      (payload) => {
        if (payload == null) {
          return;
        }

        this.errorMessage.set(null);
        const sub = this.spaceGridService
          .updateSpaceRow(row.id, payload)
          .subscribe({
            next: (updated) => {
              this.rowData.update((rows) =>
                rows.map((item) => (item.id === updated.id ? updated : item))
              );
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

  deleteSpaceRow(row: SpaceRow) {
    this.errorMessage.set(null);

    const sub = this.spaceGridService.deleteSpaceRow(row.id).subscribe({
      next: () => {
        this.rowData.update((rows) =>
          rows.filter((item) => item.id !== row.id)
        );
      },
      error: (error: unknown) => {
        this.errorMessage.set(this.toErrorMessage(error));
      }
    });
    this.subscriptions.push(sub);
  }

  onGridReady(e: GridReadyEvent) {
    console.log(e.type);
  }

  onGridFindChanged(e: FindChangedEvent) {
    if (this.colData == null) {
      return;
    }
    e.api.addValueColumns([]);
  }

  onRowClicked(e: RowClickedEvent<SpaceRow>) {
    if (e.data != null) {
      this.showSuccessModal({ name: `${e.data.company} (${e.data.mission})` });
    }
  }

  showSuccessModal(matDialogData: UserDialogData) {
    const dialogRef = this.dialog.open<
      UserDetailsModalComponent,
      UserDialogData,
      { updated: boolean }
    >(UserDetailsModalComponent, {
      disableClose: true,
      ...matDialogStyleProperties,
      data: {
        ...matDialogData
      }
    });

    const sub = dialogRef.afterClosed().subscribe((res) => {
      if (res?.updated) {
        console.log("Refreshed data...");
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

  private openSpaceGridDialog(dialogData: SpaceGridDialogData) {
    const dialogRef = this.dialog.open<
      SpaceGridDialogComponent,
      SpaceGridDialogData,
      SpaceRowPayload
    >(SpaceGridDialogComponent, {
      disableClose: true,
      ...matDialogStyleProperties,
      data: {
        ...dialogData
      }
    });

    return dialogRef.afterClosed();
  }

  private formatDate(value: unknown): string {
    if (value instanceof Date && !Number.isNaN(value.getTime())) {
      return value.toISOString().slice(0, 10);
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
