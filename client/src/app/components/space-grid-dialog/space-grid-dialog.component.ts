import { Component, computed, inject } from "@angular/core";
import { toSignal } from "@angular/core/rxjs-interop";
import {
  AbstractControl,
  FormControl,
  FormGroup,
  ReactiveFormsModule,
  ValidationErrors,
  ValidatorFn,
  Validators
} from "@angular/forms";
import { MatButtonModule } from "@angular/material/button";
import { MatCheckboxModule } from "@angular/material/checkbox";
import {
  MAT_DIALOG_DATA,
  MatDialogModule,
  MatDialogRef
} from "@angular/material/dialog";
import { MatFormFieldModule } from "@angular/material/form-field";
import { MatInputModule } from "@angular/material/input";

import {
  MIN_MISSION_PRICE,
  SpaceRow,
  SpaceRowPayload
} from "../../shared/models/space-grid.model";

export type SpaceGridDialogData = {
  mode: "create" | "edit";
  row?: SpaceRow;
};

function notBlankValidator(control: AbstractControl): ValidationErrors | null {
  const value = String(control.value ?? "").trim();
  return value.length > 0 ? null : { blank: true };
}

function formatDateInput(date?: Date): string {
  if (date instanceof Date && !Number.isNaN(date.getTime())) {
    return date.toISOString().slice(0, 10);
  }
  return new Date().toISOString().slice(0, 10);
}

@Component({
  selector: "app-space-grid-dialog",
  standalone: true,
  imports: [
    MatButtonModule,
    MatCheckboxModule,
    MatDialogModule,
    MatFormFieldModule,
    MatInputModule,
    ReactiveFormsModule
  ],
  templateUrl: "./space-grid-dialog.component.html",
  styleUrl: "./space-grid-dialog.component.css"
})
export class SpaceGridDialogComponent {
  readonly data = inject<SpaceGridDialogData>(MAT_DIALOG_DATA);
  private readonly dialogRef = inject(
    MatDialogRef<SpaceGridDialogComponent, SpaceRowPayload>
  );

  readonly MIN_PRICE = MIN_MISSION_PRICE;
  readonly requiredTextValidators: ValidatorFn[] = [
    Validators.required,
    notBlankValidator
  ];
  readonly priceValidators: ValidatorFn[] = [
    Validators.required,
    Validators.min(this.MIN_PRICE)
  ];

  readonly missionControl = new FormControl<string>(
    this.data.row?.mission ?? "",
    {
      nonNullable: true,
      validators: this.requiredTextValidators
    }
  );
  readonly companyControl = new FormControl<string>(
    this.data.row?.company ?? "",
    {
      nonNullable: true,
      validators: this.requiredTextValidators
    }
  );
  readonly locationControl = new FormControl<string>(
    this.data.row?.location ?? "",
    {
      nonNullable: true,
      validators: this.requiredTextValidators
    }
  );
  readonly rocketControl = new FormControl<string>(
    this.data.row?.rocket ?? "",
    {
      nonNullable: true,
      validators: this.requiredTextValidators
    }
  );
  readonly dateControl = new FormControl<string>(
    formatDateInput(this.data.row?.date),
    {
      nonNullable: true,
      validators: [Validators.required]
    }
  );
  readonly timeControl = new FormControl<string>(
    this.data.row?.time ?? "12:00:00 UTC",
    {
      nonNullable: true,
      validators: this.requiredTextValidators
    }
  );
  readonly priceControl = new FormControl<number>(
    this.data.row?.price ?? this.MIN_PRICE,
    {
      nonNullable: true,
      validators: this.priceValidators
    }
  );
  readonly successfulControl = new FormControl<boolean>(
    this.data.row?.successful ?? true,
    {
      nonNullable: true
    }
  );

  readonly spaceRowForm = new FormGroup({
    mission: this.missionControl,
    company: this.companyControl,
    location: this.locationControl,
    rocket: this.rocketControl,
    date: this.dateControl,
    time: this.timeControl,
    price: this.priceControl,
    successful: this.successfulControl
  });

  readonly formStatus = toSignal(this.spaceRowForm.statusChanges, {
    initialValue: this.spaceRowForm.status
  });
  readonly isSubmitDisabled = computed(() => this.formStatus() !== "VALID");

  getRequiredTextError(control: FormControl<string>, label: string): string {
    if (control.hasError("required") || control.hasError("blank")) {
      return `${label} is required.`;
    }
    return "";
  }

  getPriceErrorMessage(): string {
    if (this.priceControl.hasError("required")) {
      return "Price is required.";
    }
    if (this.priceControl.hasError("min")) {
      return `Price must be ${this.MIN_PRICE} or greater.`;
    }
    return "";
  }

  handleCancel() {
    this.dialogRef.close();
  }

  handleSubmit() {
    if (this.spaceRowForm.invalid) {
      this.spaceRowForm.markAllAsTouched();
      return;
    }

    const raw = this.spaceRowForm.getRawValue();
    this.dialogRef.close({
      mission: raw.mission.trim(),
      company: raw.company.trim(),
      location: raw.location.trim(),
      rocket: raw.rocket.trim(),
      date: new Date(`${raw.date}T00:00:00Z`),
      time: raw.time.trim(),
      price: Number(raw.price),
      successful: raw.successful
    });
  }
}
