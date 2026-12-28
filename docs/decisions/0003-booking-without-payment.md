# 0003: Booking without online payment

Date: 2026-12-28. Status: accepted, until a payment gateway is chosen.

## Decision

There is no payment gateway for now. A player holds slots for 10 minutes, checks
them and presses Confirm. The booking is then confirmed, and the player pays the
venue directly. This replaces these parts of the Phase 1 specification for now:

| Specification | For now |
|---|---|
| Online bookings are prepaid, with no pay-at-venue | The player pays the venue |
| BR-08: confirmed when payment succeeds | Confirmed when the player confirms |
| BR-09, BR-11, BR-12: platform fee, payment methods, refunds | Left out. The total is the court price |

The other booking rules still apply (BR-03 to BR-07, BR-10 and BR-20).

## What follows from it

- A unique index on court and start time stops a slot being sold twice. The start
  is the real time, because 1 AM can belong to two dates.
- A hold ends by its time alone. Nothing has to run for the slots to be free.
- A name and mobile number are required to confirm, because a player loses nothing
  by not turning up. The number is not verified.
- A deleted account leaves its past bookings without a player. An upcoming booking
  blocks deletion, and players cannot cancel until US-09 is built.

## Before launch

- Venues must be able to see their bookings (US-13). Today nothing tells them.
- Players must be able to cancel (US-09).
