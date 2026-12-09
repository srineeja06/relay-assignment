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