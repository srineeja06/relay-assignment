# NOTES

## Part 1: Read and think

### 1. My interpretation of the problem
Delivery providers send events, each event contains sent, delivered, opened or clicked information for each contact for a particular campaign. 
For example, "John opened the summer_sale message". 
A batch of such events is sent to my service, which stores them and shows marketers the totals for each campaign on a dashboard. 
The service says how many events it received, accepted, found duplicated, conflicts, or rejected. 
Providers retry, so the same event can arrive twice and must not be counted twice. Events can also arrive out of order or broken.
### 2. Assumptions
I assume each event is identified by event id provider assigns it for each event.
I assume if same event is received with different content then it counts it as conflict. 
I assume service says how many opens and also how many unique contacts opened. 
I assume service rejects the events which are broken like for example field is empty or timestamp is invalid. 
I assume it doesn't refuse whole batch of events of different campaigns for one bad event. 
I assume service stores them even the order is not correct like for example John opened before it says message delivered to John
### 3. Ambiguities I noticed in the brief
The brief doesn't say what to do if one event is rejected. the provider retry all the events again along with accepted ones and rejected ones.
The brief doesn't say how to recognise retried events. I choose event_id.
The brief says how many opens but it doesn't say they are total open events so I labelled them clearly totals.opened and unique_contacts.opened.
The brief doesn't say much what to do when same id arrives with different content. So I store the first content and next content as conflict.
I store the first since I can't tell which version is correct. For example, if event_009 came once as sent and once as clicked.
### 4. Questions I would ask the PM
What should we do about the rejected events or broken events how to resolve them and resend them?
Are the event ids sent by all providers unique? 
If two providers send same event id i need to keep provider id along with event id?
When same event id arrives with different content(once as sent and again once as clicked) which version is correct to store?
On the dashboard what should Opened mean the total event opens or the the number of individual opens?
How live must the dashboard must be seconds or minutes?
### 5. What I prioritised, and in what order
Receiving events (POST /events) without double counting. If a retry is counted twice, every number is wrong.
Showing the numbers (GET stats). Marketers need the totals per campaign.
Two requests at the same time. The same event arriving twice at once must still count once. I use a lock for this.
## Part 4: Scale memo
100 million events a day is a huge amount of data.
### What breaks 
My service keeps every event and every contacts in memory, so memory runsout first as it remembers forever.Every request waits for the same lock on one machine, so one crash can stop everything.
### What should i change
1. Store in real database instead of memory with `event_id` as unique key.
2. Saving one event per database call is slow, so collect a group of events and write them in one call.
3. Providers retry if we are slow so queue helps to reply fast.
4. One machine can't handle everything.distributing each campaign's data among different servers.
### Would you introduce a queue? What new problems does that create? 
Yes. A queue makes the reply fast, but the dashboard can fall behind when events pile up in the queue.
### Where can duplicates now appear?
A queue can deliver a message more than once, so the final save must ignore repeats, and the unique event_id does that.
### What would I monitor?
I'd watch traffic, rejects and duplicates, queue lag, request speed.
## Part 5: Angry marketer
At 10.00 the dashboard showed opened 250,000 and delivered 970,000. At 10.30 it showed opened 248,000 and delivered 975,000. Delivered went up but opened went down.
### Possiblities
1. Providers filter out automatic opens and report them as not real ones.
2. Unsubscribe or deletions by some people removed some contacts.
3. Conflict was resolved. An event first counted as "opened" was later corrected to different type.
4. Dashboard changed from total opens to unique opens.
5. Different time zones were used by the numbers.
### What I would do
I would check the raw events i.e.,the individual records (250,000 separate opened events). I would count the opened events that had arrived by 10.00 and by 10.30.
- If the raw events didn't drop but the dashboard dropped, then it is dashboard communication problem.
- If the raw events also dropped, then some events removed or changed.
**Is the delivered number rising actually suspicious?** No. Delivery arrive late so the count slowly move to sent. It would be suspicious only if delivered count is above sent.
The suspicious number is opened going down, because a count that only adds events should never decrease.
## What I completed
- Part 1: notes on my understanding,assumptions,questions.
- Part 2: the service
- Part 3: found the bugs in debugging program and wrote BUGS.md
- Part 4: the scale memo
- Part 5: the angry marketer
- README.md and AI_USAGE.md files
**What I skipped**: Saving data to database. Events in memory may lost when the service restarts.I didn't understand the counter session so i skipped it.
## If I had another day
- Save events into database so the data is saved and not lost even when service restarts.
- Learn Go more so I can explain service myself more clearly.
- Try to suggest what to display in the dashboard.