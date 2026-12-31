import { Component, inject } from "@angular/core";
import { MatButtonModule } from "@angular/material/button";
import {
  MAT_DIALOG_DATA,
  MatDialogModule,
  MatDialogRef
} from "@angular/material/dialog";

export type UserDialogData = {
  name: string;
};

@Component({
  selector: "app-user-modal",
  standalone: true,
  imports: [MatButtonModule, MatDialogModule],
  template: `
    <h2 mat-dialog-title>User Details</h2>

    <mat-dialog-content class="pt-2">
      <p class="text-sm text-gray-700">
        Name: <span class="font-medium">{{ data.name }}</span>
      </p>
    </mat-dialog-content>

    <mat-dialog-actions align="end">
      <button mat-button type="button" (click)="close()">Close</button>
      <button color="primary" mat-flat-button type="button" (click)="save()">
        Save
      </button>
    </mat-dialog-actions>
  `
})
export class UserDetailsModalComponent {
  protected readonly data = inject<UserDialogData>(MAT_DIALOG_DATA);
  private readonly dialogRef = inject(MatDialogRef<UserDetailsModalComponent>);

  close() {
    this.dialogRef.close();
  }

  save() {
    this.dialogRef.close({
      updated: true
    });
  }
}
