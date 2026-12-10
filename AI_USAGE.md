## Tools used
Claude(chat) for the whole assignment.
## What i used it for
- I am new to this topic, so I asked Claude to explain the problem, providers, events, campaigns and contacts are, and what sent, delivered, opened, clicked mean.
- I am new to Go. Claude wrote the service code and the tests. I copied the code into my project without editing it. I then ran `go vet`, `go test` and `go test -race` myself, and loaded the seed file to check the results.
- I also used Claude to understand the problem (events, providers, duplicates, totals vs unique). I wrote first drafts of the assumptions, ambiguities and scale memo myself, and Claude helped me understand more clearly.
- Claude found the 4 bugs I first tried to understand them before fixing them and checked them aganist expect_output.
## One thing AI helped me understand
I learned by trying first. Claude asked me questions and I answered with what I understood. Then Claude corrected me and explained the part I had wrong.
Examples:
-  I first thought an event and a campaign were the same thing. Claude showed me an example table (one campaign, two contacts, six events), and then I got clarity about them more clearly.
- I knew opened can be counted as totals, but I messed with unique opens and total opens. After the correction I can explain it: one person opening 3 times adds 3 to totals and 1 to unique_contacts.
- I first said a duplicate gets a 200 reply "because it shows the number of events received". Claude explained the real reason: if we answered with an error, the provider would keep retrying the same event. 200 means "got it, stop sending".
- Claude suggested to give me answers before giving the notes and then helped me to correct them and understand the concept more clearly.
## How well I understand the code
I can explain the logic: duplicates are found by event_id, a duplicate and a conflict are different, one bad event does not fail the batch, a lock makes "check, store and count" one step, duplicates get a 200 so the provider stops retrying, and totals count events while unique_contacts counts people.
I do not know Go syntax well, and I could not have written the service from scratch.