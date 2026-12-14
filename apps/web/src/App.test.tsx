import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { useAuth } from "@/hooks/useAuth";
import api from "@/lib/axios";
import { queryClient } from "@/lib/queryClient";
import App from "./App";

// No request leaves the test process. Lists stay in their loading state,
// which is enough to see which page a path leads to.
vi.mock("@/lib/axios", () => ({
  default: { post: vi.fn(), get: vi.fn() },
}));

function open(path: string) {
  window.history.pushState({}, "", path);
  render(<App />);
  return userEvent.setup();
}

function signIn() {
  useAuth.setState({
    isAuthenticated: true,
    token: "test-token",
    user: {
      id: 1,
      name: "テスト",
      email: "test@example.com",
      created_at: "2026-12-01T00:00:00Z",
    },
  });
}

beforeEach(() => {
  vi.mocked(api.get).mockReset();
  vi.mocked(api.get).mockReturnValue(new Promise(() => {}));
  vi.mocked(api.post).mockReset();
  queryClient.clear();
  useAuth.setState({ isAuthenticated: false, token: null, user: null });
});

describe("where creating a plan leads", () => {
  it("opens the chat at /plans/new when signed in", () => {
    signIn();
    open("/plans/new");

    expect(screen.getByText("チャットで作る")).toBeTruthy();
    expect(screen.getByRole("log", { name: "会話" })).toBeTruthy();
  });

  it("keeps the form at /plans/new/manual, reachable from the chat", async () => {
    signIn();
    const user = open("/plans/new");

    await user.click(screen.getByRole("link", { name: "フォームで作る" }));

    expect(window.location.pathname).toBe("/plans/new/manual");
    expect(screen.queryByRole("log", { name: "会話" })).toBeNull();
    expect(screen.getByLabelText(/タイトル/)).toBeTruthy();
  });

  it("goes from the plan list's button to the chat", async () => {
    signIn();
    const user = open("/plans");

    await user.click(screen.getByRole("link", { name: "新しいプラン" }));

    expect(window.location.pathname).toBe("/plans/new");
    expect(screen.getByRole("log", { name: "会話" })).toBeTruthy();
  });

  it.each(["/plans/new", "/plans/new/manual"])(
    "sends someone who is not signed in from %s to the login page",
    (path) => {
      open(path);

      expect(window.location.pathname).toBe("/login");
      expect(screen.queryByRole("log", { name: "会話" })).toBeNull();
    },
  );
});
