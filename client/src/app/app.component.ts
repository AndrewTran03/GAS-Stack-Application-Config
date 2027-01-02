import { Component, signal } from "@angular/core";
import { RouterOutlet } from "@angular/router";

import { APP_NAME } from "./app.config";
import { HeaderComponent } from "./components/header/header.component";

@Component({
  selector: "app-root",
  imports: [RouterOutlet, HeaderComponent],
  templateUrl: "./app.component.html",
  styleUrl: "./app.component.css"
})
export class AppComponent {
  protected readonly title = signal(APP_NAME);
}
