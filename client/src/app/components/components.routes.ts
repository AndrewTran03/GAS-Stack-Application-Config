import { Routes } from "@angular/router";

export const ComponentsRoutes: Routes = [
  {
    // route: '/component/product'
    path: "product",
    loadComponent: () =>
      import("./product/product.component").then((c) => c.ProductComponent)
  },
  {
    // route: '/component/grid'
    path: "grid",
    loadComponent: () =>
      import("./grid/grid.component").then((c) => c.GridComponent)
  }
];
