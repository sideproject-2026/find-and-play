import type { Metadata } from "next";
import Link from "next/link";
import { DraftLegalPage } from "@/components/legal-page";
import { ACCOUNT_URL } from "@/lib/auth-urls";

export const metadata: Metadata = { title: "Privacy policy" };

export default function PrivacyPage() {
  return (
    <DraftLegalPage title="Privacy policy">
      <p>You can search courts and view venues without an account.</p>
      <h2>What we collect when you register</h2>
      <ul>
        <li>Your email address, so you can sign in.</li>
        <li>Your name and mobile number, so a venue knows who booked and can reach you.</li>
        <li>If you use Google to sign in, the name, email address and photo on that account.</li>
      </ul>
      <h2>Who sees it</h2>
      <ul>
        <li>A venue sees your name and mobile number only when you book with it. We keep past bookings after you delete your account, without your details.</li>
        <li>
          Clerk, the service that runs our sign-in, stores your sign-in details and may
          keep them outside the Philippines.
        </li>
      </ul>
      <h2>Your choices</h2>
      <p>
        You can change your name and mobile number, or delete your account, on{" "}
        <Link href={ACCOUNT_URL} className="underline">
          your account page
        </Link>
        . You have rights over your personal data under the Data Privacy Act of 2012
        (Republic Act 10173).
      </p>
      <h2>Still to be written</h2>
      <p>The company’s legal name, a data protection contact, and how long data is kept.</p>
    </DraftLegalPage>
  );
}
