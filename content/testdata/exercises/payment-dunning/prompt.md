A subscription business emails customers whose card charge failed. The billing service's `Dunning` schedules a reminder `ReminderAfter` (72 hours) after a failed charge and cancels it if the invoice is paid first. Other `Reminders` implementations (for SMS, for the enterprise plan) are on the way, so the timing checks go in a shared helper, `checkDunning`, which each implementation's test runs inside a `synctest` bubble.

## Your task
A change last month sent reminders after 72 minutes instead of 72 hours, and no test noticed: the delay is a constant, and checking it for real would mean a test that waits three days. Write `checkDunning` so that it catches mistakes like that.

## Requirements
- `checkDunning` reports, with `t.Errorf` or `t.Fatalf`, any `Reminders` from `newDunning` that doesn't do all of these: **the reminder for a failed charge is emailed exactly `ReminderAfter` after `ChargeFailed`, not a moment earlier or later, and only once**; an invoice paid before its reminder is due never gets one.
- It passes for the real `Dunning` (`TestDunning`).
- It runs inside the bubble `TestDunning` sets up and takes no real time. It leaves nothing scheduled when it returns.
