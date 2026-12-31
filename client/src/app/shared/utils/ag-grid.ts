import { AllCommunityModule, ModuleRegistry } from "ag-grid-community";

let isAgGridRegistered = false;

export function registerAgGridModules() {
  if (isAgGridRegistered) {
    return;
  }
  ModuleRegistry.registerModules([AllCommunityModule]);
  isAgGridRegistered = true;
}
