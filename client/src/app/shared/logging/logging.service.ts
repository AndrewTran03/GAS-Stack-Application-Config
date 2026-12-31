import { Injectable } from "@angular/core";
import { type Logger as PinoLogger } from "pino";

import { DEFAULT_LOGGING_CONFIG, type LoggingConfig } from "./logging.config";
import { type Field, fieldsToObject } from "./logging.types";
import { createPino } from "./pino.factory";

@Injectable({
  providedIn: "root"
})
export class LoggerService {
  private logger: PinoLogger | null = null;
  private isInitialized = false;

  private ensureInitialized() {
    if (!this.isInitialized || this.logger == null) {
      this.initialize(DEFAULT_LOGGING_CONFIG);
    }
  }

  initialize(config: LoggingConfig) {
    this.logger = createPino(config);
    this.isInitialized = true;
  }

  trace(message: string, ...fields: Field[]) {
    this.ensureInitialized();
    this.logger!.trace(fieldsToObject(fields), message);
  }

  debug(message: string, ...fields: Field[]) {
    this.ensureInitialized();
    this.logger!.debug(fieldsToObject(fields), message);
  }

  info(message: string, ...fields: Field[]) {
    this.ensureInitialized();
    this.logger!.info(fieldsToObject(fields), message);
  }

  warn(message: string, ...fields: Field[]) {
    this.ensureInitialized();
    this.logger!.warn(fieldsToObject(fields), message);
  }

  error(message: string, ...fields: Field[]) {
    this.ensureInitialized();
    this.logger!.error(fieldsToObject(fields), message);
  }

  fatal(message: string, ...fields: Field[]) {
    this.ensureInitialized();
    this.logger!.fatal(fieldsToObject(fields), message);
  }

  with(...fields: Field[]): LoggerService {
    this.ensureInitialized();

    const child = new LoggerService();
    child.logger = this.logger!.child(fieldsToObject(fields));
    child.isInitialized = true;

    return child;
  }

  get raw(): PinoLogger {
    this.ensureInitialized();
    return this.logger!;
  }
}
