import { provideHttpClient } from "@angular/common/http";
import {
  ApplicationConfig,
  isDevMode,
  provideBrowserGlobalErrorListeners
} from "@angular/core";
import { provideRouter } from "@angular/router";
import { AllCommunityModule, ModuleRegistry } from "ag-grid-community";

import { routes } from "./app.routes";
import { DEFAULT_LOGGING_CONFIG } from "./shared/logging/logging.config";
import { provideLoggingInitializer } from "./shared/logging/logging.initializer";

ModuleRegistry.registerModules([AllCommunityModule]);

export const APP_NAME = "GAS-Stack-Application";

export const appConfig: ApplicationConfig = {
  providers: [
    provideBrowserGlobalErrorListeners(),
    provideHttpClient(),
    provideRouter(routes),
    provideLoggingInitializer({
      level: isDevMode() ? "debug" : "info",
      service: APP_NAME,
      environment: isDevMode() ? "development" : "production",
      version: DEFAULT_LOGGING_CONFIG.version
    })
  ]
};
