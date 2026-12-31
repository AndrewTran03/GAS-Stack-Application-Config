import { ComponentFixture, TestBed } from "@angular/core/testing";

import { SpaceGridComponent } from "./space-grid.component";

describe("SpaceGridComponent", () => {
  let component: SpaceGridComponent;
  let fixture: ComponentFixture<SpaceGridComponent>;

  beforeEach(async () => {
    await TestBed.configureTestingModule({
      imports: [SpaceGridComponent]
    }).compileComponents();

    fixture = TestBed.createComponent(SpaceGridComponent);
    component = fixture.componentInstance;
    await fixture.whenStable();
  });

  it("should create", () => {
    expect(component).toBeTruthy();
  });
});
