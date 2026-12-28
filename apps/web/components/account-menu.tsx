"use client";

import { Show, SignInButton, SignUpButton, UserButton } from "@clerk/nextjs";
import { ACCOUNT_URL } from "@/lib/auth-urls";

// Accounts are deleted on the account page, which also removes our own copy of
// the player's data. Clerk's profile window would only remove the sign-in.
const PROFILE = { appearance: { elements: { profileSection__danger: { display: "none" } } } };

/** Sign in and Register, or the player's menu. Signing in returns to the same page. */
export function AccountMenu() {
  return (
    <div className="flex min-h-11 min-w-39 items-center justify-end gap-1">
      <Show when="signed-out">
        <SignInButton>
          <button type="button" className="min-h-11 cursor-pointer rounded-md px-3 font-semibold hover:underline">
            Sign in
          </button>
        </SignInButton>
        <SignUpButton forceRedirectUrl={ACCOUNT_URL}>
          <button
            type="button"
            className="min-h-11 cursor-pointer rounded-md bg-accent px-4 font-semibold text-accent-ink"
          >
            Register
          </button>
        </SignUpButton>
      </Show>
      <Show when="signed-in">
        <UserButton userProfileProps={PROFILE}>
          <UserButton.MenuItems>
            <UserButton.Link label="Your details" labelIcon={<PersonIcon />} href={ACCOUNT_URL} />
          </UserButton.MenuItems>
        </UserButton>
      </Show>
    </div>
  );
}

function PersonIcon() {
  return (
    <svg viewBox="0 0 16 16" fill="currentColor" aria-hidden="true">
      <circle cx="8" cy="4.5" r="3" />
      <path d="M2 14.5a6 6 0 0 1 12 0z" />
    </svg>
  );
}
