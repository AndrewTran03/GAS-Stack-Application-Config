import { Component } from "@angular/core";
import { MatButtonModule } from "@angular/material/button";
import { MatIconModule } from "@angular/material/icon";
import { ICellRendererAngularComp } from "ag-grid-angular";
import { ICellRendererParams } from "ag-grid-community";

import { SpaceRow } from "../../shared/models/space-grid.model";
import { Optional } from "../../shared/types";

export type SpaceGridActionsCellParams = ICellRendererParams<SpaceRow> & {
  onEdit: (row: SpaceRow) => unknown;
  onDelete: (row: SpaceRow) => unknown;
};

@Component({
  selector: "app-space-grid-actions-cell",
  imports: [MatButtonModule, MatIconModule],
  template: `
    <div class="flex h-full items-center gap-1">
      <button
        aria-label="Edit mission"
        color="primary"
        mat-icon-button
        type="button"
        (click)="handleEdit()"
      >
        <mat-icon class="text-orange-400!">edit</mat-icon>
      </button>
      <button
        aria-label="Delete mission"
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
export class SpaceGridActionsCellComponent implements ICellRendererAngularComp {
  private params: Optional<SpaceGridActionsCellParams> = null;

  agInit(params: SpaceGridActionsCellParams) {
    this.params = params;
  }

  refresh(params: SpaceGridActionsCellParams): boolean {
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
