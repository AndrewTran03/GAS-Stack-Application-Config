import { Component, signal } from "@angular/core";
import { MatButtonModule } from "@angular/material/button";
import { MatDialog } from "@angular/material/dialog";
import { AgGridAngular } from "ag-grid-angular";
import type {
  ColDef,
  FindChangedEvent,
  GridReadyEvent,
  RowClickedEvent
} from "ag-grid-community";
import { Subscription } from "rxjs";

import { SpaceRow } from "../../shared/models/grid.model";
import { Prettify } from "../../shared/types";
import { matDialogStyleProperties } from "../../shared/utils/dialog-properties.types";
import {
  UserDetailsModalComponent,
  UserDialogData
} from "./user-modal.component";

@Component({
  selector: "app-grid",
  imports: [AgGridAngular, MatButtonModule],
  templateUrl: "./grid.component.html",
  styleUrl: "./grid.component.css"
})
export class GridComponent {
  // Row Data: The data to be displayed.
  protected readonly rowData = signal<SpaceRow[]>([
    {
      mission: "Starlink-15 (v1.0)",
      company: "SpaceX",
      location: "Cape Canaveral, FL, USA",
      date: new Date("2020-10-24"),
      time: "15:31:00 UTC",
      rocket: "Falcon 9",
      price: 50_000_000,
      successful: true
    }
  ]);
  protected readonly colData: Subscription | null = null;

  // Column Definitions: Defines & controls grid columns.
  protected readonly colDefs: Prettify<{ field: keyof SpaceRow }>[] = [
    { field: "mission" },
    { field: "company" },
    { field: "location" },
    { field: "date" },
    { field: "price" },
    { field: "successful" }
    // { field: "rocket" }
  ];

  // Default Column Definitions: Apply configuration across all columns
  protected readonly defaultColDef: ColDef = {
    filter: true
  };

  constructor(private readonly dialog: MatDialog) {}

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

    dialogRef.afterClosed().subscribe((res) => {
      if (res?.updated) {
        console.log("Refreshed data...");
      }
    });
  }
}
