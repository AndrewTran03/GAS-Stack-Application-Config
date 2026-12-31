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
import { MatSelectModule } from "@angular/material/select";

import {
  Category,
  MIN_PRODUCT_PRICE,
  Product,
  PRODUCT_CATEGORIES,
  ProductPayload
} from "../../shared/models/product.model";

export type ProductDialogData = {
  mode: "create" | "edit";
  product?: Product;
};

function notBlankValidator(control: AbstractControl): ValidationErrors | null {
  const value = String(control.value ?? "").trim();
  return value.length > 0 ? null : { blank: true };
}

@Component({
  selector: "app-product-dialog",
  standalone: true,
  imports: [
    MatButtonModule,
    MatCheckboxModule,
    MatDialogModule,
    MatFormFieldModule,
    MatInputModule,
    MatSelectModule,
    ReactiveFormsModule
  ],
  templateUrl: "./product-dialog.component.html",
  styleUrl: "./product-dialog.component.css"
})
export class ProductDialogComponent {
  readonly data = inject<ProductDialogData>(MAT_DIALOG_DATA);
  private readonly dialogRef = inject(
    MatDialogRef<ProductDialogComponent, ProductPayload>
  );

  readonly MIN_PRICE = MIN_PRODUCT_PRICE;
  readonly categories = PRODUCT_CATEGORIES;

  readonly nameValidators: ValidatorFn[] = [
    Validators.required,
    notBlankValidator
  ];
  readonly categoryValidators: ValidatorFn[] = [Validators.required];
  readonly priceValidators: ValidatorFn[] = [
    Validators.required,
    Validators.min(this.MIN_PRICE)
  ];

  readonly nameControl = new FormControl<string>(
    this.data.product?.name ?? "",
    {
      nonNullable: true,
      validators: this.nameValidators
    }
  );
  readonly categoryControl = new FormControl<Category>(
    this.data.product?.category ?? "FRUIT",
    {
      nonNullable: true,
      validators: this.categoryValidators
    }
  );
  readonly priceControl = new FormControl<number>(
    this.data.product?.price ?? this.MIN_PRICE,
    {
      nonNullable: true,
      validators: this.priceValidators
    }
  );
  readonly isPerishableControl = new FormControl<boolean>(
    this.data.product?.isPerishable ?? true,
    {
      nonNullable: true
    }
  );

  readonly productForm = new FormGroup({
    name: this.nameControl,
    category: this.categoryControl,
    price: this.priceControl,
    isPerishable: this.isPerishableControl
  });

  readonly formStatus = toSignal(this.productForm.statusChanges, {
    initialValue: this.productForm.status
  });
  readonly isSubmitDisabled = computed(() => this.formStatus() !== "VALID");

  getNameErrorMessage(): string {
    if (
      this.nameControl.hasError("required") ||
      this.nameControl.hasError("blank")
    ) {
      return "Product name is required.";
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
    if (this.productForm.invalid) {
      this.productForm.markAllAsTouched();
      return;
    }

    const raw = this.productForm.getRawValue();
    this.dialogRef.close({
      name: raw.name.trim(),
      category: raw.category,
      price: Number(raw.price),
      isPerishable: raw.isPerishable
    });
  }
}
