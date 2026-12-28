export const DAYS = [
  "Sunday",
  "Monday",
  "Tuesday",
  "Wednesday",
  "Thursday",
  "Friday",
  "Saturday",
];

/** 0 to 26, where 24 and up is past midnight: 26 is "2 AM". */
export function formatHour(hour: number): string {
  const h = hour % 24;
  if (h === 0) return "12 MN";
  if (h === 12) return "12 NN";
  return h < 12 ? `${h} AM` : `${h - 12} PM`;
}

export function formatHours(start: number, end: number): string {
  return `${formatHour(start)} to ${formatHour(end)}`;
}

export function formatPeso(amount: number): string {
  return `₱${amount.toLocaleString("en-PH")}`;
}

export function formatPriceRange(min: number | null, max: number | null) {
  if (min === null || max === null) return "Ask venue for rates";
  return min === max
    ? formatPeso(min)
    : `${formatPeso(min)} to ${formatPeso(max)}`;
}

/** Bit 0 is Sunday; 127 is every day. */
export function formatDays(mask: number): string {
  if (mask === 127) return "Every day";
  return DAYS.filter((_, i) => mask & (1 << i))
    .map((d) => d.slice(0, 3))
    .join(", ");
}

export function capitalize(text: string): string {
  return text.charAt(0).toUpperCase() + text.slice(1);
}

/** +639171234567 becomes 0917 123 4567. Anything else is returned as it is. */
export function formatMobile(number: string): string {
  return number.replace(/^\+63(\d{3})(\d{3})(\d{4})$/, "0$1 $2 $3");
}
