# BUGS.md
I ran the orginal code saved its output as actual_before.txt and compared it with the expected_output.txt.
Two rums one the same input gave different outputs. The difference was huge.
## Bug 1: 
**What:** A retried event was counted again.
**Why:** The seen events id was created inside the processBatch so for every batch it throws away.
**Fix:** Moved seen to variable next to stats and `openedBy`.
**Verified:** Before it showed sent = 2022 (expected 1987), after the fix: sent = 1987.
## Bug 2:
**What:** Contact who opened who opened two campaigns are counted as one only.
**Why:** The unique opens are counted by ContactId alone.
**Fix:** Along with `ContactId` `CampaignId` was added in the track.
**Verified:** Before it showed opens = 549 (expected 942), after fix it shows opens = 942.
## Bug 3:
**What:** Wrong Date. Some dates does not exist in the expected output.
**Why:** ev.Timestamp.Local() converts computer's time, so late UTC events move to next day.
**Fix:** Changed `ev.Localstamp.local()` to `.UTC()`
**Verified:** Before: cmp_D 2026-08-01 delivered=114 (expected 146). After: cmp_D 2026-08-01 delivered=146
## Bug 4:
**What:** The same input gave different outputs when ran twice
**Why:** Two workers read the same number at the same moment, both write the same answer, so one increment is lost.
**Fix:** Added `var mu sync.Mutex` and `mu.lock()` and `defer mu.Unlock()` at apply
**Verified:** Before i found 8 data races after fix i ran code 20 times and got same expected output.
## Final:
- `fc actual.txt expected_output.txt`: Comparing files actual.txt and EXPECTED_OUTPUT.TXT
FC: no differences encountered
- `git diff -- stat` for main.go:  1 file changed, 11 insertions(+), 4 deletions(-)