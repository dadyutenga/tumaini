import { describe, expect, it } from "vitest";
import { redactUrls, scrubUrls } from "./monitoring";

describe("redactUrls", () => {
  it("hides approval link and public API tokens", () => {
    expect(redactUrls("https://bms.example.com/approve/abc123")).toBe(
      "https://bms.example.com/approve/:token",
    );
    expect(redactUrls("GET /api/v1/public/design-approvals/abc123/file")).toBe(
      "GET /api/v1/public/design-approvals/:token/file",
    );
    expect(redactUrls("/approve/:token")).toBe("/approve/:token");
    expect(redactUrls("/api/v1/sales/123")).toBe("/api/v1/sales/123");
  });

  it("hides query strings, which carry search text", () => {
    expect(redactUrls("https://bms.example.com/customers?q=Asha%20Juma")).toBe(
      "https://bms.example.com/customers?[Filtered]",
    );
    expect(redactUrls("GET /api/v1/search?q=0712345678&limit=5")).toBe(
      "GET /api/v1/search?[Filtered]",
    );
    expect(redactUrls("/approve/abc?x=1")).toBe("/approve/:token?[Filtered]");
    expect(redactUrls("Is this right?")).toBe("Is this right?");
  });
});

describe("scrubUrls", () => {
  it("rewrites nested strings and survives cycles", () => {
    const event: Record<string, unknown> = {
      request: { url: "https://bms.example.com/approve/secret" },
      breadcrumbs: [{ data: { url: "/api/v1/search?q=secret" } }],
      exception: { values: [{ value: "Failed to load /api/v1/public/design-approvals/secret" }] },
      sdkProcessingMetadata: { url: "/approve/secret" },
    };
    event.self = event;
    scrubUrls(event);
    const sent = JSON.stringify({ ...event, self: undefined, sdkProcessingMetadata: undefined });
    expect(sent).not.toContain("secret");
    expect(sent).toContain("/approve/:token");
    expect(sent).toContain("/api/v1/search?[Filtered]");
  });
});
