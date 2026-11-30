A wholesaler's onboarding service checks every new supplier against the national companies registry before their first invoice can be paid. The registry runs several mirrors, any of which can be slow or briefly unavailable, so `Lookup` asks all of them at once and takes the first record that comes back. Suppliers sign up all day, so many lookups run at once.

## Your task
There is a bug in `Lookup`. Fix it so it meets the requirements below.

## Requirements
- Every mirror is asked at once. `Lookup` returns the first company record any mirror returns, as soon as it has it, and the mirrors still working are cancelled through their `ctx`.
- A mirror that fails doesn't decide the answer. If every mirror fails, `Lookup` returns as soon as the last one has, with an error wrapping each mirror's error, as `<mirror name>: <error>`.
- If the caller's `ctx` is done first, `Lookup` returns at once with an error wrapping `ctx.Err()`.
- Nothing `Lookup` started is left behind once the mirrors have returned. There's always at least one mirror.
