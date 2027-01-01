# User stories

**Status:** first draft, January 1, 2027, for review

A learning app with a human mentor. A student gets one short module, a "capsule", at a time and takes a one-minute quiz after it. The result decides the next capsule. A parent or tutor can join, see how it's going and steer.

It is modeled on [The Goodnight Minute](https://github.com/pkwdenterprise/goodnight-minute): one small web app, reminders as notifications, no app store, and as little stored about people as possible.

## Who it's for

| Person | What they want |
|---|---|
| **Student** | To get ready for an AP exam in spare minutes, on a bus or a train, without planning what to study |
| **Parent** | To help without hovering, even if they don't know the subject |
| **Tutor** | To see where each student is stuck before a session, and set work between sessions |
| **Operator** | To run it cheaply, publish correct content and hold very little personal data |

"Mentor" below means a parent or a tutor. Both get the same tools.

## Words we use

- **Capsule:** one idea, readable in about three minutes, with its source credited.
- **Quiz:** about three questions that take one minute, right after the capsule.
- **Topic:** the part of the course a capsule belongs to. Each capsule has one.
- **Progress:** for each topic, one of *new*, *learning*, *shaky* or *solid*.

## Priorities

- **Now:** needed for the first release
- **Next:** soon after, once students are using it
- **Later:** worth keeping in mind

---

## 1. Getting started

### S1. Try a capsule before signing up (Now)
As a student, I want to open a link and do a capsule straight away, so I can tell if it's worth my time.

- The first capsule and quiz work with no account, name, email or number.
- Nothing needs to be installed.
- It works on a phone screen, one-handed.

### S2. Turn on a daily capsule (Now)
As a student, I want a reminder at a time I choose, so studying fits my commute.

- The default is one a day. I pick the time.
- Reminders are notifications. On an iPhone, the app explains how to add itself to the home screen first.
- Turning them on takes no name, email or number.
- No notifications during quiet hours, which I can change.

### S3. Keep my progress on another device (Next)
As a student, I want to move to a new phone without starting over.

- A one-time code from the old device opens my progress on the new one.
- No email or phone number is needed.

## 2. Learning

### S4. Read a capsule on the go (Now)
As a student, I want one small idea at a time, so I can finish before my stop.

- It takes about three minutes and covers one idea.
- It names its source and license, with a link.
- If I leave halfway, I come back to the same place.

### S5. Use it with no signal (Next)
As a student on a train, I want the next capsule to open offline.

- The next capsule and its quiz are saved on my phone ahead of time.
- Answers given offline are sent once I'm connected, and counted once.

### S6. Take a one-minute quiz (Now)
As a student, I want a quick check after each capsule, so I know whether it stuck.

- About three questions, with a one-minute guide. Running out of time doesn't throw away my answers.
- After each answer I see whether it was right, and why.
- I can skip the quiz. A skip isn't scored as a wrong answer.

### S7. Get the right next capsule (Now)
As a student, I want the app to choose what's next from how I did, so I don't waste time.

| How the quiz went | What comes next |
|---|---|
| All right | A new topic. This one returns later for a quick review |
| Some wrong | Another capsule on the same topic, explained differently |
| Mostly wrong | The earlier topic this one builds on |
| Skipped | The plan carries on, and the topic stays as it was |

- A capsule my mentor assigned comes first.
- The app tells me in one line why I got this one.
- Fixed rules decide, so the same results always give the same next capsule.

### S8. Get more capsules (Now)
As a student, I want more than one a day when I have time.

- I can choose one, two or three reminders a day.
- I can open another capsule at any time, whatever my setting.

### S9. Speed up before the exam (Now)
As a student, I want the pace to rise as the exam gets closer.

- The app knows the exam date for my subject.
- As it gets close, the app offers a faster pace with more review. It changes only if I say yes.
- I can go back to the slower pace at any time.
- After the exam, reminders stop.

### S10. See how I'm doing (Now)
As a student, I want a simple view of what's solid and what's shaky.

- Each topic shows as new, learning, shaky or solid.
- No rankings against other students, and no predicted AP score.

### S11. Miss a few days without guilt (Now)
As a student, I want to come back after a break without a pile waiting.

- Missed capsules don't stack up.
- If I ignore several reminders in a row, the app goes quiet and then sends one gentle invitation.
- I can pause for a week or more.

## 3. Mentoring

### M1. Connect with a student (Now)
As a mentor, I want to invite a student, so I can help.

- I share a link or a short code. It expires, and works once.
- The student sees what I'll be able to see, and must accept.
- A student can also invite me in the same way.

### M2. See how a student is doing (Now)
As a mentor, I want a one-screen summary, so I know where to help.

- It shows capsules finished this week, progress by topic, and the topics that are shaky.
- It opens with the one thing most worth knowing.
- It makes sense to a parent who has never taken the subject.

### M3. Assign a capsule (Now)
As a mentor, I want to choose what comes next, so the work matches what we're doing together.

- I can browse by topic and read any capsule and quiz before assigning it.
- The student gets it next, marked as coming from me.
- I can see whether it was done and how it went, and take it back if it hasn't been started.

### M4. Adjust the plan (Next)
As a mentor, I want to change the mix, so the app follows my judgment.

- I can put a topic first, skip a topic, or ask for more review.
- I can suggest a different pace. The student decides.
- The student can see every change I make.

### M5. Get a suggested next step (Next)
As a mentor, I want the app to suggest what to do, especially if I don't know the subject.

- One or two suggestions at a time, such as "Assign the capsule on X" or "Ask them to explain Y to you".
- Each says what it is based on.
- I can accept with one tap, or dismiss it. Nothing is assigned without me.

### M6. Send encouragement (Next)
As a mentor, I want to send a short "well done", so the student knows someone noticed.

- I choose from a few ready-made messages. There is no open chat in the app.

### M7. Help several students (Next)
As a tutor, I want all my students on one page.

- A list with the students who most need attention at the top.
- Each student's information stays separate, and no student sees another.

### M8. Have more than one mentor (Later)
As a student, I want both a parent and a tutor to help.

- Each connects separately, and I can remove either one.
- Mentors can see what the other has assigned.

### M9. Hear from the app once a week (Later)
As a mentor, I want a weekly notification, so I don't have to remember to check.

- It's off until I turn it on.

## 4. Privacy and trust

### P1. Know what is kept (Now)
As a student or parent, I want a plain answer about what the app stores.

| Kept | Not kept |
|---|---|
| A random ID | Name, email, phone number or school |
| The address for sending notifications, encrypted and stored apart from activity | Location |
| Time zone, reminder times and subject | Date of birth |
| Capsules done, quiz results and topic progress | What else is on the phone |
| Who is connected to whom, by random ID, and that the student said they are 13 or over | Ads, trackers or visitor IDs |

- The student can add a nickname so a mentor can tell students apart. The app asks them not to use their full name.

### P2. Stay in control of what a mentor sees (Now)
As a student, I want to know what my mentor sees, and to be able to end it.

- One page shows exactly what they see.
- Either of us can disconnect at any time, and the mentor's access ends at once.
- Mentors see results by topic. They don't see the time of day I studied.

### P3. Delete everything (Now)
As a student, I want to erase my information myself.

- One button in Settings, with one confirmation.
- It removes my progress, connections and notification address.

### P4. Keep younger children out of the first release (Now)
As the operator, I want the app to be for students 13 and over, so we don't collect information from younger children by accident.

- The app asks for an age range before it stores anything, and doesn't push people toward an answer.
- Anyone under 13 can't turn on reminders or connect to a mentor, and nothing about them is stored.

### P5. Be free for a month, with no surprises (Now)
As a student or parent, I want to try it free, with no card.

- The first month is free and needs no payment details.
- It never turns into a paid plan by itself.
- The app says clearly when the month ends and what happens to progress.

## 5. Content and running it

### O1. Publish capsules from open sources (Now)
As the operator, I want every capsule to come from material we're allowed to use.

- Each capsule records its source, link, license and what we changed.
- A capsule can't be published without them.
- Material marked for non-commercial use is flagged, so it can be kept out of a paid version.
- No questions are copied from College Board exams.

### O2. Check capsules before students see them (Now)
As the operator, I want a person to approve each capsule and quiz.

- Each has been read by someone who knows the subject.
- Students can report a mistake with one tap.
- A capsule can be corrected or withdrawn without losing anyone's progress.

### O3. See whether it's working (Now)
As the operator, I want counts, not profiles.

- Totals for visits, first capsules, reminders turned on, quizzes finished and mentors connected.
- For each question, how often it's answered wrong, so bad questions stand out.
- Nothing on the page leads back to one student.

### O4. Run it like The Goodnight Minute (Now)
As the operator, I want the same setup, so there's nothing new to look after.

- One Go program, with pages rendered on the server and a little JavaScript.
- Vercel with Neon Postgres when live, and SQLite for trying it on a laptop.
- One command starts it locally, with a pretend phone and a way to skip ahead in time.

### O5. Add a second subject (Later)
As the operator, I want to add another AP subject without changing the program.

- A subject is its topics, capsules, quizzes and exam date.

---

## First release

The **Now** stories, for one subject. It's ready when:

1. A new student can go from a link to a finished quiz with nothing to install or sign up for.
2. A reminder arrives the next day with a capsule chosen from that quiz.
3. A parent can connect, see progress and assign a capsule, and the student gets it next.
4. Either of them can disconnect, and the student can delete everything.

**Not in the first release:** open chat, video, AI tutoring, school or class accounts, leaderboards, payments, and students under 13.

## To decide

1. **Which subject first?** Suggested: **AP U.S. History.** It had 516,738 test takers in 2025 [1], and many of its original documents are in the public domain, so they can stay if the app becomes paid. The 2027 exam is on Friday, May 7 [2]. One capsule a day from today is about 126 capsules.
2. **Free material or a paid app?** OpenStax, the best-known source of free textbooks, now licenses its books for non-commercial use and asks for permission otherwise [3]. Before charging, we need that permission, or capsules written from public domain and commercially usable sources. Deciding now avoids rewriting them later.
3. **What does "free for a month" mean?** These stories assume one month from each student's first reminder. The Goodnight Minute uses fixed dates for everyone. What follows, and who pays, is open.
4. **Is 13 the right minimum age?** U.S. rules require a parent's verified consent before collecting personal information from children under 13 [4]. Some states add protections for teenagers. The Goodnight Minute is for adults only, so its privacy policy and terms can't be reused as they are. Have a lawyer check this before launch.
5. **Should a parent need the student's agreement?** These stories say yes, for parents and tutors alike.
6. **What's the name?** `learning-capsules` is a working name. "AP" is a College Board trademark, so it shouldn't be part of the product's name, and the site should say that College Board doesn't endorse it.

## Sources

Checked January 1, 2027.

1. [College Board: AP United States History score distributions](https://apstudents.collegeboard.org/about-ap-scores/score-distributions/ap-united-states-history)
2. [College Board: 2027 AP Exam dates](https://apstudents.collegeboard.org/exam-dates)
3. [OpenStax: licensing information](https://help.openstax.org/s/article/Licensing-information-of-OpenStax-textbooks)
4. [Federal Register: Children's Online Privacy Protection Rule](https://www.federalregister.gov/documents/2025/04/22/2025-05904/childrens-online-privacy-protection-rule)
