# MVP definition

**Status:** first draft, January 1, 2027, for review. The subject is a recommendation, not yet confirmed.

## In one sentence

**One complete subject, every topic at every level, with enough capsules and quizzes that a student could rely on it for the whole course, and a parent or tutor can guide them through it.**

The first version is narrow in features and deep in content. The [user stories](user-stories.md) describe the features. This page says what must be finished before we call it an MVP.

## The subject: AP Psychology (recommended)

Our first suggestion was U.S. History. Covering a subject completely changes that, because the two differ so much in size.

| | AP Psychology | AP U.S. History |
|---|---|---|
| Topics in the official outline | 35 [1] | 105 [2] |
| Share of the score from multiple choice | 67% [3] | 40% [4] |
| Students who took the exam | 379,235 in 2026 [5] | 516,738 in 2025 [6] |
| 2027 exam | Friday, May 14 | Friday, May 7 |
| Free material we could also charge for | Less. Mostly our own writing, checked against open sources | More. Many original documents are in the public domain |

Psychology is a third of the size, still very popular, and its exam suits short quizzes better. The cost is that we write more of it ourselves.

## How the content is organized

Subtopics let us cover everything in a topic in pieces small enough for one sitting.

| Layer | What it is | Example |
|---|---|---|
| **Course** | One exam or subject | AP Psychology |
| **Unit** | A large part of the course | Biological Bases of Behavior |
| **Topic** | One entry in the official outline | The Neuron and Neural Firing |
| **Subtopic** | One idea, small enough for one capsule | How a neuron fires |
| **Capsule** | That idea, taught at one level | How a neuron fires, at *basics* |

For example, *The Neuron and Neural Firing* could split into:

1. The parts of a neuron, and the cells that support it
2. How a neuron fires
3. How neurons pass signals to each other
4. How drugs and illness change those signals

A student's level follows them through a topic from one subtopic to the next. So a strong student covers each subtopic once, at a harder level each time, and doesn't have to repeat it at all three. Story S7 has the rules.

Small courses can leave out units or subtopics. The app doesn't require every layer.

## What each subtopic needs

One capsule at each of the three levels:

| Level | The student can | Questions ask them to |
|---|---|---|
| *Basics* | Say what it is in plain words | Recognize the idea or term |
| *Standard* | Explain it and tell it apart from similar ideas | Pick the right idea for a simple case |
| *Exam level* | Use it in an unfamiliar situation | Apply it to a scenario, study or chart, as the exam does |

And in each capsule:

- a main explanation, readable in about three minutes
- a second, shorter explanation that takes a different approach, for students who need another try
- two quizzes of three questions, so a second try has new questions
- a reason for every right and wrong answer
- its sources and their licenses

Each level stands on its own, because some students will only see one.

## What "complete" means

1. **Every topic** in the official outline is covered, in all five units.
2. **An exam skills unit** covers what the topic list doesn't: research methods, reading data, and how to approach the two written questions. About a third of the multiple-choice section tests skills other than applying concepts [7].
3. **Every subtopic** has all three levels, with everything listed above.
4. **Every unit** has mixed review quizzes that draw on all its topics.
5. **A psychology teacher** or someone equally qualified has approved each capsule.
6. **The app's own check** finds no gaps.

### How much that is

| | Estimate |
|---|---|
| Topics | 38: the 35 official ones and 3 for exam skills |
| Subtopics | About 150, at about four for each topic |
| Capsules | About 450, one at each level |
| Quiz questions | About 2,700, six for each capsule |
| Review time | About 75 hours, if each capsule takes ten minutes to check |

These are estimates until the subtopic list is written. That list is the first job, and it turns them into real numbers.

Claude can draft the capsules and quizzes. Checking them is the slow part, and it needs a person who knows the subject.

### Care with sensitive topics

Psychology covers mental illness, treatment, gender and sexuality, and students may be as young as 13. Those capsules stick to what the course requires, use respectful wording, never invite students to diagnose themselves or others, and say where to find help.

## What the app does

Every story marked **Now** in the [user stories](user-stories.md):

- **Student:** try it without signing up, a daily capsule, a one-minute quiz, levels that adapt, extra capsules, a faster pace before the exam, and a clear view of progress by unit, topic and subtopic
- **Mentor:** connect by invitation, see progress on one screen, and assign any capsule
- **Privacy:** no name, email or number, control over what a mentor sees, and delete everything
- **Operator:** courses as content files, a gap check, counts without profiles, and a made-up second course in the tests

One addition for a complete subject: **the app shows how many capsules a day it would take to cover everything before the exam.** If there isn't time, it says so and suggests what to put first. The student decides.

## What it leaves out

- A second real course
- Writing practice for the two written questions, which are 33% of the score [3]. The MVP teaches how to approach them but doesn't grade answers
- Full-length practice exams
- Typed answers, other languages, and use without a signal
- Suggested next steps for mentors, and changing a student's plan or level directly
- Payments, open chat, video and AI tutoring
- Students under 13, and countries outside the US

## Order of work

| Step | Result | Done when |
|---|---|---|
| **1. Outline** | The full list of units, topics and subtopics | A psychology teacher agrees nothing is missing |
| **2. One unit** | Unit 1 complete, in a working app | A few students and a parent use it for two weeks, and we fix what they find |
| **3. The rest** | The other four units and exam skills | The gap check passes and every capsule is approved |
| **4. Release** | The MVP | Every item under "Ready when" is true |

Step 2 is a test, not the MVP. It shows whether the capsules teach and the levels work before we write the other 80% or so.

### Timing

A student needs about 200 capsules to cover the course: about 150 subtopics, plus second tries and review.

- **For the May 14, 2027 exam:** if everything were ready by March 15, students would have 60 days, or more than three capsules a day. That suits revision, not learning the course from the start.
- **For the 2027–28 school year:** starting in mid-August leaves about 270 days, so one a day is enough.

Suggested: use this spring to test with a small group who are revising, and launch the complete MVP in **August 2027**.

## Ready when

1. All six points under "What 'complete' means" are true.
2. A new student goes from a link to a finished quiz with nothing to install or sign up for.
3. Pretend students who find it easy, hard and mixed each end at the right level, and each covers every subtopic.
4. A parent can connect, understand the progress page without help, and assign a capsule.
5. Either of them can disconnect, and the student can delete everything.
6. The made-up second course works with no change to the program.
7. The privacy policy and terms are written for teenagers and checked by a lawyer.

## How we'll know it works

Suggested targets for the first 30 students. Adjust these before launch.

- At least half still do three or more capsules a week in their fourth week.
- At least 60% of second tries go better than the first.
- Students do better on a topic's review quiz two weeks later than on their first quiz in it.
- At least half of connected mentors look at progress every week.
- Fewer than 1 in 100 capsules has a mistake reported and confirmed.

## To decide

1. **AP Psychology or AP U.S. History?** The same definition works for either. U.S. History would have three times as many topics, so about three times the writing and checking.
2. **Who checks the content?** It needs someone qualified for about 75 hours.
3. **Will we charge later?** OpenStax doesn't allow commercial use without permission [8]. To keep the option open, we write our own capsules from the start and use its book only to check facts.
4. **What happens after the free month?** The MVP can't take payments. Suggested: keep it free until payments exist, and tell people before anything changes.

## Sources

Checked January 1, 2027.

1. [College Board: AP Psychology course at a glance](https://apcentral.collegeboard.org/media/pdf/ap-psychology-course-at-a-glance-printable-poster.pdf)
2. [College Board: AP U.S. History course at a glance](https://apcentral.collegeboard.org/media/pdf/ap-united-states-history-course-at-a-glance-printable-poster.pdf)
3. [College Board: AP Psychology exam](https://apstudents.collegeboard.org/courses/ap-psychology/assessment)
4. [College Board: AP U.S. History exam](https://apstudents.collegeboard.org/courses/ap-united-states-history/assessment)
5. [College Board: AP Psychology scores](https://apstudents.collegeboard.org/about-ap-scores/score-distributions/ap-psychology)
6. [College Board: AP U.S. History scores](https://apstudents.collegeboard.org/about-ap-scores/score-distributions/ap-united-states-history)
7. [College Board: AP Psychology course page](https://apcentral.collegeboard.org/courses/ap-psychology). Applying concepts is 65% of the multiple-choice section.
8. [OpenStax: licensing information](https://help.openstax.org/s/article/Licensing-information-of-OpenStax-textbooks)
