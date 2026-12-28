import type { Metadata } from "next";
import { DraftLegalPage } from "@/components/legal-page";

export const metadata: Metadata = { title: "Terms of service" };

export default function TermsPage() {
  return (
    <DraftLegalPage title="Terms of service">
      <h2>What Find and Play does</h2>
      <p>
        Find and Play lists pickleball courts in Metro Manila with their open hours,
        rates and amenities. Each venue runs its own courts.
      </p>
      <h2>Your account</h2>
      <ul>
        <li>Give your real name and a mobile number that reaches you.</li>
        <li>Keep your sign-in to yourself.</li>
        <li>You can delete your account at any time.</li>
      </ul>
      <h2>Still to be written</h2>
      <p>
        The company’s legal name, booking, payment, cancellation and refund rules,
        liability, and how these terms can change.
      </p>
    </DraftLegalPage>
  );
}
