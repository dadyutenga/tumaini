import { Suspense } from "react";
import { createBrowserRouter } from "react-router-dom";
import * as Sentry from "@sentry/react";
import DashboardLayout from "@/components/layout/DashboardLayout";
import { ProtectedRoute } from "@/features/auth/auth";
import { routes } from "./routes";
import AuthPage from "@/pages/Auth";
import SetupPage from "@/pages/Setup";
import ForgotPassword from "@/pages/ForgotPassword";
import ClientApproval from "@/pages/ClientApproval";
import Status from "@/pages/Status";
import { PageLoader } from "@/components/shared/Display";
import { ErrorBoundary, NotFound } from "@/components/shared/RouteErrors";

// Wrapped so Sentry names page loads and navigations by route (/customers/:id) rather than by URL.
export const router = Sentry.wrapCreateBrowserRouter(createBrowserRouter)([
  {
    path: "/",
    element: (
      <ProtectedRoute>
        <DashboardLayout />
      </ProtectedRoute>
    ),
    errorElement: <ErrorBoundary />,
    children: routes.map(({ path, component: Component, permission, business }) => ({
      index: path === "/" ? true : undefined,
      path: path === "/" ? undefined : path.slice(1),
      element: (
        <ProtectedRoute permission={permission} business={business}>
          <Suspense fallback={<PageLoader />}>
            <Component />
          </Suspense>
        </ProtectedRoute>
      ),
    })),
  },
  ...["login"].map((path) => ({
    path,
    element: <AuthPage mode={path} />,
  })),
  { path: "setup", element: <SetupPage /> },
  { path: "forgot-password", element: <ForgotPassword /> },
  // Private link the client opens from an SMS to approve a design. No sign-in.
  { path: "approve/:token", element: <ClientApproval /> },
  // Titles and explanations come from the status code, in the user's language.
  ...["403", "404", "500"].map((code) => ({ path: code, element: <Status code={code} /> })),
  { path: "*", element: <NotFound /> },
]);
