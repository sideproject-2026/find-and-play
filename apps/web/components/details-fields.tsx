const INPUT = "mt-1 min-h-12 w-full rounded-md border border-line bg-surface px-4 text-ink";

/** Name and mobile number, as the account and booking forms ask for them. */
export function DetailsFields({ name, mobileNumber }: { name: string; mobileNumber: string }) {
  return (
    <>
      <div>
        <label htmlFor="name" className="font-semibold">
          Name
        </label>
        <input
          id="name"
          name="name"
          autoComplete="name"
          required
          maxLength={100}
          defaultValue={name}
          className={INPUT}
        />
      </div>
      <div>
        <label htmlFor="mobileNumber" className="font-semibold">
          Mobile number
        </label>
        <input
          id="mobileNumber"
          name="mobileNumber"
          type="tel"
          autoComplete="tel"
          required
          maxLength={20}
          placeholder="0917 123 4567"
          defaultValue={mobileNumber}
          className={`${INPUT} placeholder:text-muted`}
        />
      </div>
    </>
  );
}
