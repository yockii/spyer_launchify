import { Application, Events } from "@wailsio/runtime";
import { LauncherService } from "./bindings/spyer_launchify/handler";

window.close = () => {
  Application.Quit();
};

Events.On("error", ({ data }) => {
  const errorContainer = document.getElementById("errorContainer");
  errorContainer.innerText = data;
});

Events.On("progress-update", ({ data }) => {
  const fill = document.getElementById("progressFill");
  const status = document.getElementById("status");

  const { process, step } = data;

  if (status && typeof step === "string") {
    status.innerText = step;
  }

  if (fill && typeof process === "number") {
    const percent = Math.min(100, Math.max(0, process));
    fill.style.width = percent + "%";
    fill.innerText = `${percent}%`;
  }
});

LauncherService.Start();
