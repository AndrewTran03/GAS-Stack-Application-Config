import { Component, signal } from "@angular/core";
import { MatAnchor, MatButton } from "@angular/material/button";
import { RouterLinkWithHref, RouterOutlet } from "@angular/router";

@Component({
  selector: "app-root",
  imports: [RouterOutlet, RouterLinkWithHref, MatAnchor, MatButton],
  templateUrl: "./app.component.html",
  styleUrl: "./app.component.css"
})
export class AppComponent {
  protected readonly title = signal("gas-angular-frontend");
}
