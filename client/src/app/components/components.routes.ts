import { Routes } from "@angular/router";

export const ComponentsRoutes: Routes = [
  {
    // route: '/components/product'
    path: "product",
    loadComponent: () =>
      import("./product/product.component").then((c) => c.ProductComponent)
  },
  {
    // route: '/components/space-grid'
    path: "space-grid",
    loadComponent: () =>
      import("./space-grid/space-grid.component").then(
        (c) => c.SpaceGridComponent
      )
  }
];
