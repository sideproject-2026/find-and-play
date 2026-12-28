import type { Metadata } from "next";
import { SignIn } from "@clerk/nextjs";
import { Suspense } from "react";

export const metadata: Metadata = { title: "Sign in" };

export default function SignInPage() {
  return (
    <div className="flex min-h-128 justify-center px-4 py-12">
      <Suspense>
        <SignIn />
      </Suspense>
    </div>
  );
}
