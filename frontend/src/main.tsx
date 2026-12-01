// First, so Sentry is running before the router module is evaluated.
import { monitoringEnabled } from "./instrument";
import React from "react";
import { createRoot } from "react-dom/client";
import * as Sentry from "@sentry/react";
import { App } from "./app/App";
import "./styles.css";

createRoot(
  document.getElementById("root")!,
  monitoringEnabled
    ? {
        onUncaughtError: Sentry.reactErrorHandler(),
        onCaughtError: Sentry.reactErrorHandler(),
        onRecoverableError: Sentry.reactErrorHandler(),
      }
    : undefined,
).render(
  <React.StrictMode>
    <App />
  </React.StrictMode>,
);
