import type { Metadata } from "next";
import { auth } from "@clerk/nextjs/server";
import { SignOutButton } from "@clerk/nextjs";
import { Suspense } from "react";
import { DeleteAccount } from "@/components/delete-account";
import { DetailsForm } from "@/components/details-form";
import { getMe } from "@/lib/api";
import { ACCOUNT_URL } from "@/lib/auth-urls";
import { formatMobile } from "@/lib/format";

export const metadata: Metadata = { title: "Your account" };

export default function AccountPage() {
  return (
    <div className="mx-auto max-w-5xl px-4 py-8 sm:py-12">
      <h1 className="text-5xl font-extrabold">Your account</h1>
      <Suspense fallback={<p className="mt-4 text-muted">Loading your details…</p>}>
        <Account />
      </Suspense>
    </div>
  );
}

async function Account() {
  const { getToken, redirectToSignIn } = await auth();
  const token = await getToken();
  if (!token) return redirectToSignIn({ returnBackUrl: ACCOUNT_URL });

  const player = await getMe(token);
  if (!player) {
    return (
      <div className="mt-4">
        <p className="mb-4">We could not confirm your sign-in. Sign out, then sign in again.</p>
        <SignOutButton>
          <button
            type="button"
            className="min-h-12 cursor-pointer rounded-md bg-accent px-6 font-semibold text-accent-ink"
          >
            Sign out
          </button>
        </SignOutButton>
      </div>
    );
  }
  return (
    <div className="mt-4 max-w-md">
      <p className="mb-6 text-muted">
        {player.mobileNumber
          ? "The venue sees your name and mobile number when you book a court."
          : "Add your name and mobile number. The venue sees them when you book a court."}
      </p>
      <DetailsForm
        email={player.email}
        name={player.name}
        mobileNumber={formatMobile(player.mobileNumber)}
      />
      <DeleteAccount />
    </div>
  );
}
