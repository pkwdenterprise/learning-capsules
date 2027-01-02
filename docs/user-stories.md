# User stories

**Status:** fifth draft, January 1, 2027, for review. The [MVP definition](mvp.md) says what the first release must contain. These stories rest on two key requirements: any subject, any exam, and a level that adapts to each student.

A learning app with a human mentor. A student gets one short module, a "capsule", at a time and takes a one-minute quiz after it. The result decides the next capsule. A parent or tutor can join, see how it's going and steer.

It is modeled on [The Goodnight Minute](https://github.com/pkwdenterprise/goodnight-minute): one small web app, reminders as notifications, no app store, and as little stored about people as possible.

## Key requirement 1: any subject, any exam

**The app must grow from one AP subject to many kinds of course, such as the SAT or India's UPSC Civil Services exam, without being rebuilt.** If a design choice makes that harder, we choose differently, even in the first release.

In practice:

1. **A course is content, not code.** Its topics, capsules, quizzes, dates, marking, languages and wording live in its own files. Adding a course of a kind the app already supports needs no change to the program.
2. **Nothing in the program assumes AP.** No AP names, dates, scores or rules in the code, the database or the shared pages.
3. **New abilities are shared.** When a course needs something new, such as typed answers, it's built once for every course to use.
4. **We prove it early.** A tiny second course, unlike AP, runs in our tests from the first release (story C2).

The courses we have in mind differ in ways that matter:

| | AP subject | SAT | UPSC Civil Services |
|---|---|---|---|
| What is studied | One subject | Skills: reading, writing, math | Many subjects, plus current events [5] |
| Exam dates | One main date a year [2] | Several a year, chosen by the student [6] | Once a year, in stages: Prelims, Mains, interview [5] |
| Answers | Multiple choice and written, in most subjects | Multiple choice, and some typed answers in math [7] | Multiple choice in Prelims, written in Mains [5] |
| Wrong answers | No penalty | No penalty | Lose a third of the question's marks in Prelims [5] |
| Language | English, for most subjects | English | Hindi and English in Prelims [5] |
| Students | Mostly teenagers | Mostly teenagers | Adults |
| Likely mentor | Parent or tutor | Parent or tutor | Coach, or someone who has passed |

We don't build all of this now. The first release has one real course, but the way courses are stored leaves room for every row above.

## Key requirement 2: it adapts to the student

**Each student works at the level that suits them, topic by topic.** When something is easy, the app moves up to a harder level. When something is hard, it stays on the same subtopic and level, and goes down a level if that's what the student needs. Nobody is rushed past something they haven't understood, or held back on something they know.

Story S7 has the rules. They work the same way in every course.

## Who it's for

| Person | What they want |
|---|---|
| **Student** | To get ready for an exam in spare minutes, on a bus or a train, without planning what to study |
| **Parent** | To help without hovering, even if they don't know the subject |
| **Tutor or coach** | To see where each student is stuck before a session, and set work between sessions |
| **Operator** | To run it cheaply, publish correct content and hold very little personal data |

"Mentor" below means a parent, tutor, coach or anyone else the student accepts. All get the same tools.

## Words we use

- **Course:** everything for one exam or subject, such as AP Psychology or the SAT. It can have stages, such as Prelims and Mains.
- **Capsule:** one subtopic taught at one level, readable in about three minutes, with its source credited. It includes a second explanation for another try.
- **Quiz:** about three questions that take one minute, right after the capsule.
- **Unit, topic, subtopic:** how a course is divided. A unit holds topics, and a topic holds subtopics. A subtopic is one idea, small enough for one capsule. A small course can leave out units or subtopics.
- **Level:** how hard a capsule and its quiz are. There are three: *basics*, *standard* and *exam level*. A student has a level for each topic, and carries it from one subtopic to the next. They can be at exam level in one topic and basics in another.
- **Progress:** for each topic, one of *new*, *learning*, *shaky* or *solid*. A topic is solid once every subtopic has gone well at *standard* or higher, and a mixed review of the topic goes well at *exam level*.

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
- The kinds of question, and whether wrong answers cost marks, come from the course.

### S7. Move up, stay or step down (Now)
As a student, I want the next capsule to match how I'm doing, so it's never too easy or too hard for long.

| How the quiz went | What comes next |
|---|---|
| All right | The next subtopic, one level up. At exam level, it stays there |
| Any wrong, first try | The same subtopic and level, explained a different way, with new questions |
| Most right, second try | The next subtopic, same level |
| Most wrong, second try | The same subtopic, one level down |
| Most wrong, second try, at the lowest level | An earlier subtopic this one builds on, then back here |
| Skipped or not finished | Nothing changes. The level stays as it was |

- Every subtopic gets covered. One finished at *basics* comes back later at *standard*.
- After a topic's last subtopic, a quick review asks one question on each of them. Any subtopic I get wrong reopens.
- A new topic starts at *standard*. It starts at *exam level* if my last two topics went easily, or at *basics* if they were hard.
- If I go back to an earlier subtopic and still can't do this one, the app moves on, marks it as stuck and returns to it later. My mentor can see that.
- I can say "too easy" or "too hard" after any capsule. The next one moves one level that way.
- A capsule my mentor assigned comes first, and its quiz counts like any other.
- The app tells me in one line why I got this one. Stepping down is worded as a different way in, not a failure.
- How fast I answer isn't used, so nobody is marked down for reading slowly.
- These rules are the same for every course. A course can adjust the numbers, such as how soon a topic returns.
- Fixed rules decide, so the same results always give the same next capsule.

### S8. Get more capsules (Now)
As a student, I want more than one a day when I have time.

- I can choose one, two or three reminders a day.
- I can open another capsule at any time, whatever my setting.

### S9. Speed up before the exam (Now)
As a student, I want the pace to rise as the exam gets closer.

- The course lists its exam dates. If there are several, I pick mine and can change it.
- If I have no date, the pace stays as I set it.
- As it gets close, the app offers a faster pace with more review. It changes only if I say yes.
- I can go back to the slower pace at any time.
- After the exam, reminders stop. If the course has another stage, the app offers it.

### S10. See how I'm doing (Now)
As a student, I want a simple view of what's solid and what's shaky.

- Each topic shows as new, learning, shaky or solid, with its level. I can open a topic to see its subtopics.
- No rankings against other students, and no predicted exam score.

### S11. Miss a few days without guilt (Now)
As a student, I want to come back after a break without a pile waiting.

- Missed capsules don't stack up.
- If I ignore several reminders in a row, the app goes quiet and then sends one gentle invitation.
- I can pause for a week or more.

### S12. Revise quickly when the exam is close (Now)
As a student who has already taken most of the course, I want to skip what I know, so I can spend the last weeks on what I don't.

- The app offers this route when the exam is close. I can choose it, or the full one, at any time.
- Each topic starts with its quick review. If I do well, the topic is done.
- If not, only the subtopics I got wrong open up, and the rules in S7 apply.
- The app shows how many capsules a day it takes to cover what's left. If there isn't time, it suggests what to put first.

## 3. Mentoring

### M1. Connect with a student (Now)
As a mentor, I want to invite a student, so I can help.

- I share a link or a short code. It expires, and works once.
- The student sees what I'll be able to see, and must accept.
- A student can also invite me in the same way.

### M2. See how a student is doing (Now)
As a mentor, I want a one-screen summary, so I know where to help.

- It shows capsules finished this week, progress and level by topic, and the topics that are shaky or stuck.
- It opens with the one thing most worth knowing.
- It makes sense to a parent who has never taken the subject.

### M3. Assign a capsule (Now)
As a mentor, I want to choose what comes next, so the work matches what we're doing together.

- I can browse by topic, subtopic and level, and read any capsule and quiz before assigning it.
- The student gets it next, marked as coming from me.
- I can see whether it was done and how it went, and take it back if it hasn't been started.

### M4. Adjust the plan (Next)
As a mentor, I want to change the mix, so the app follows my judgment.

- I can put a topic first, skip a topic, or ask for more review.
- I can move a student up or down a level in a topic. The app carries on adapting from there.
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
| Time zone, country, reminder times, courses and exam date | Date of birth |
| Capsules done, quiz results, and progress and level by topic | What else is on the phone |
| Who is connected to whom, by random ID, and that the student said they are old enough | Ads, trackers or visitor IDs |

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
As the operator, I want the first release to be for students in the US who are 13 or over, so we don't collect information from younger children by accident.

- The minimum age is a setting for each country, because the rules differ (story C8).
- The app asks for an age range before it stores anything, and doesn't push people toward an answer.
- Anyone under the minimum age can't turn on reminders or connect to a mentor, and nothing about them is stored.

### P5. Be free for a month, with no surprises (Now)
As a student or parent, I want to try it free, with no card.

- The first month is free and needs no payment details.
- It never turns into a paid plan by itself.
- The app says clearly when the month ends and what happens to progress.

## 5. Many courses

These stories carry the key requirement above.

### C1. Add a course without changing the program (Now)
As the operator, I want to add a course by adding files, so each new one is a content job.

- A course's files hold its name, country, languages, stages, exam dates, units, topics, subtopics, which ones build on others, levels, marking, capsules, quizzes and sources.
- The app checks the files and says plainly what is missing or wrong before a course can go live.
- Each course has its own link, name and disclaimer, such as who owns the exam's name.
- The check also looks for gaps: every subtopic needs a capsule at each level, each with two explanations and two quizzes.
- Correcting a course doesn't affect another course, or anyone's progress.

### C2. Prove it with a second course (Now)
As the operator, I want a tiny course that is nothing like AP in our tests, so we notice at once if the program starts assuming AP.

- It's made up, has two short topics, one of them with subtopics, and capsules at all three levels. It's never shown to students.
- It has two stages, several exam dates, a penalty for wrong answers and two languages.
- Pretend students run through it: one who finds it easy, one who finds it hard and one who is mixed. Each must end up at the right level, with every subtopic covered.
- The whole path runs on it: capsule, quiz, next capsule, mentor view, assignment.
- A release can't go out if it fails.

### C3. Use the kinds of question an exam uses (Now for multiple choice, Next for the rest)
As a student, I want quizzes that feel like my exam.

- **Now:** multiple choice, with marking set by the course.
- **Next:** typed answers, such as a number in SAT math, and questions about a short passage, chart or formula.
- **Later:** short written answers, as in UPSC Mains. I compare mine with a model answer, or my mentor reads it. The app doesn't grade it.

### C4. Take more than one course (Next)
As a student, I want to study for two exams at once, such as an AP subject and the SAT.

- I still get one plan for the day, not one pile for each course.
- If both exams are close, the nearer one comes first, and I can change that.
- My mentor sees only the courses I've shared with them.

### C5. Study in my language (Next)
As a student, I want capsules in the language I'll take the exam in.

- I can switch languages, and my progress stays.
- From the first release, capsule text and the app's own wording are stored by language, even with only English.
- A capsule with no translation says so and shows the original.

### C6. Keep up with current events (Next)
As a UPSC student, I want capsules on recent events that matter for my exam.

- These capsules carry a date, and stop being sent once they're out of date.
- They follow the same rules for sources and review as every other capsule.

### C7. Reuse capsules between courses (Later)
As the operator, I want one capsule to serve several courses where they overlap.

- A capsule is written and corrected once, and each course decides where it fits.

### C8. Follow each country's rules (before opening in a new country)
As the operator, I want age, consent and privacy settings for each country, so a course can open there lawfully.

- A course can't open in a country until its settings and privacy wording have been reviewed.
- In India, rules taking effect in May 2027 treat everyone under 18 as a child [8]. They generally require a parent's verified consent and restrict tracking children's behavior, with some exceptions for education.
- UPSC students are adults, which makes it a simpler first course for India than one for school students.

## 6. Content and running it

### O1. Publish capsules from open sources (Now)
As the operator, I want every capsule to come from material we're allowed to use.

- Each capsule records its source, link, license and what we changed.
- A capsule can't be published without them.
- Material marked for non-commercial use is flagged, so it can be kept out of a paid version.
- No questions are copied from real exams unless their owner allows it.

### O2. Check capsules before students see them (Now)
As the operator, I want a person to approve each capsule and quiz.

- Each has been read by someone who knows the subject, who also confirms its level.
- Students can report a mistake with one tap.
- A capsule can be corrected or withdrawn without losing anyone's progress.

### O3. See whether it's working (Now)
As the operator, I want counts, not profiles.

- Totals for visits, first capsules, reminders turned on, quizzes finished and mentors connected.
- For each question, how often it's answered wrong, so bad questions and capsules at the wrong level stand out.
- Nothing on the page leads back to one student.

### O4. Run it like The Goodnight Minute (Now)
As the operator, I want the same setup, so there's nothing new to look after.

- One Go program, with pages rendered on the server and a little JavaScript.
- Vercel with Neon Postgres when live, and SQLite for trying it on a laptop.
- One command starts it locally, with a pretend phone and a way to skip ahead in time.

---

## First release

The first release, or MVP, is the **Now** stories with one complete subject: every topic and subtopic, at every level. The [MVP definition](mvp.md) says exactly what that includes, what it leaves out and when it's ready.

## To decide

1. **Which course first?** Decided: **AP Psychology.** The [full outline](ap-psychology-outline.md) is ready for the teacher's review.
2. **Free material or a paid app?** OpenStax, the best-known source of free textbooks, now licenses its books for non-commercial use and asks for permission otherwise [3]. Before charging, we need that permission, or capsules written from public domain and commercially usable sources. Deciding now avoids rewriting them later.
3. **What does "free for a month" mean?** These stories assume one month from each student's first reminder. Decided since: AP Psychology is free for everyone through the May 14 exam. What follows, and who pays, is open.
4. **Is 13 the right minimum age?** U.S. rules require a parent's verified consent before collecting personal information from children under 13 [4]. Some states add protections for teenagers. The Goodnight Minute is for adults only, so its privacy policy and terms can't be reused as they are. Have a lawyer check this before launch.
5. **Should a parent need the student's agreement?** These stories say yes, for parents and tutors alike.
6. **What's the name?** `learning-capsules` is a working name. "AP" is a College Board trademark, so it shouldn't be part of the product's name, and the site should say that College Board doesn't endorse it. Since the app will cover other exams too, the name shouldn't suggest AP, one country or one age group.
7. **Which course second?** Suggested: **SAT.** It has the same students, country and mentors as AP, so it mostly tests new kinds of question. UPSC would test languages, stages and a new country all at once.

## Sources

Checked January 1, 2027.

1. Moved to the [MVP definition](mvp.md)
2. [College Board: 2027 AP Exam dates](https://apstudents.collegeboard.org/exam-dates)
3. [OpenStax: licensing information](https://help.openstax.org/s/article/Licensing-information-of-OpenStax-textbooks)
4. [Federal Register: Children's Online Privacy Protection Rule](https://www.federalregister.gov/documents/2025/04/22/2025-05904/childrens-online-privacy-protection-rule)
5. Union Public Service Commission exam pattern, from secondary sources: [Careers360](https://competition.careers360.com/articles/upsc-cse-2027), [PW OnlyIAS](https://pwonlyias.com/upsc-cse-2027/). Check against the official notice on upsc.gov.in, expected January 13, 2027, before building the course.
6. [College Board: SAT dates and deadlines](https://satsuite.collegeboard.org/sat/dates-deadlines)
7. [Testbook: SAT exam](https://testbook.com/en-us/sat-exam) (secondary source)
8. India's Digital Personal Data Protection Rules, 2025, from secondary sources: [DPDPA.com](https://www.dpdpa.com/cdpo/module-07.html), [India Briefing](https://www.india-briefing.com/news/dpdp-rules-2025-india-data-protection-law-compliance-40769.html). Have a lawyer confirm.
