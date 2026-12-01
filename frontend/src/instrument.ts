// Error and performance reporting to Sentry. main.tsx imports this first, so it is running before
// any other module. Without VITE_SENTRY_DSN nothing is sent.
import { useEffect } from "react";
import {
  createRoutesFromChildren,
  matchRoutes,
  useLocation,
  useNavigationType,
} from "react-router-dom";
import * as Sentry from "@sentry/react";
import { scrubUrls } from "@/lib/monitoring";

const dsn = import.meta.env.VITE_SENTRY_DSN;

/** Whether reporting is on. main.tsx reads it: package.json declares "sideEffects": false, so a
 * build would drop a bare `import "./instrument"` and Sentry would never start. */
export const monitoringEnabled = Boolean(dsn);

if (dsn) {
  Sentry.init({
    dsn,
    environment:
      import.meta.env.VITE_SENTRY_ENVIRONMENT ||
      (import.meta.env.DEV ? "development" : "production"),
    release: import.meta.env.VITE_SENTRY_RELEASE || undefined,
    integrations: [
      Sentry.reactRouterBrowserTracingIntegration({
        useEffect,
        useLocation,
        useNavigationType,
        createRoutesFromChildren,
        matchRoutes,
      }),
    ],
    // Every page load and navigation while developing, one in ten in production.
    tracesSampleRate: import.meta.env.DEV ? 1.0 : 0.1,
    // Pages show customers' and staff members' details, and requests carry passwords and ID
    // numbers: send no bodies, cookies or user details, and no header values but the content type.
    dataCollection: {
      userInfo: false,
      cookies: false,
      httpBodies: [],
      httpHeaders: { request: { allow: ["content-type"] }, response: false },
      // Search boxes and filters put names and phone numbers in query strings.
      urlQueryParams: false,
    },
    // Spans are streamed (the default), so they pass beforeSendSpan rather than beforeSendTransaction.
    beforeSend: scrubUrls,
    beforeSendSpan: scrubUrls,
    beforeSendLog: scrubUrls,
    beforeBreadcrumb: scrubUrls,
  });
}
