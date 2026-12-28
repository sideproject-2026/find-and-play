# 0002: Sign-in with Clerk

Date: 2026-12-28. Status: accepted.

## Decision

Players register and sign in with an email address or Google, through Clerk
(US-05). Mobile number and Facebook sign-in are left out of Phase 1.

There are no passwords. Someone who uses an email address gets a one-time code by
email each time they sign in, so email sign-in depends on that message arriving.

## What follows from it

- Searching courts and viewing venues never needs an account.
- The website sends Clerk's session token to the API. The API checks it with
  Clerk's Go SDK and accepts only tokens issued to `WEB_ORIGIN`.
- Clerk owns the email address. The `players` table owns the name and mobile
  number, because Clerk's own phone field would need a paid SMS check. The
  number is therefore not verified.
- The API copies the email address from Clerk whenever a player opens their
  account, so it needs no webhook yet.
- Players delete their account through `DELETE /v1/me`, which removes our data and
  the Clerk user together. Turn off "Allow users to delete their accounts" in the
  Clerk dashboard, because that path skips our table.
- Clerk asks for consent to the terms and the privacy policy at registration and
  records when it was given.

## Before launch

- Create the production Clerk instance, with our own Google credentials.
- Replace the draft text on `/terms` and `/privacy`, and set their public
  addresses in Clerk.
- Clerk stores personal data outside the Philippines. Confirm this with whoever
  reviews the privacy policy.
