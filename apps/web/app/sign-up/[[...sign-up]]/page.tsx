import type { Metadata } from "next";
import { SignUp } from "@clerk/nextjs";
import { Suspense } from "react";

export const metadata: Metadata = { title: "Register" };

export default function SignUpPage() {
  return (
    <div className="flex min-h-128 justify-center px-4 py-12">
      <Suspense>
        <SignUp />
      </Suspense>
    </div>
  );
}
