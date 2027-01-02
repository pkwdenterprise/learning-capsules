# learning-capsules

Bite-sized study capsules with a one-minute quiz. How a student does decides what comes next: harder when it's easy, another explanation when it isn't, and a step down if that doesn't help. Parents, tutors and coaches will be able to guide them.

It starts with AP Psychology and is built to grow to any subject or exam, such as the SAT or India's UPSC. **A course is content, not code.**

One Go program serves the pages. It runs on Vercel with a Neon Postgres database, or on any server with a disk using SQLite.

## Try it

You need Go 1.25 or later and a C compiler (Xcode command line tools on a Mac, `build-essential` on Linux). The compiler is only for SQLite.

    go run . -dev

Open the address it prints. Every capsule is open, including those a teacher hasn't checked, and everything is erased when you stop it. `go test ./...` sends pretend students through every course.

## What works now

- Read a capsule, take its quiz and get the next one, with no sign-up
- Levels that adapt, a second explanation, reviews after each topic, "too easy" and "too hard", and skipping
- Progress by topic and subtopic
- Layouts for phones, tablets and laptops, with a day and a night look
- Delete everything with one button
- `/admin`: totals by day, and the questions missed most often

Not built yet: daily reminders, the faster pace and revision route before an exam, and everything for mentors.

## Go live on Vercel and Neon

1. In Neon, create a project for this app alone. Press *Connect* and copy the connection string.
2. In Vercel, import this repository. `vercel.json` has the build settings.
3. Under *Settings > Environment Variables*, add these for Production only, then redeploy:

| Name | Value |
|---|---|
| `DATABASE_URL` | Neon's connection string |
| `ADMIN_PASSWORD` | At least 12 characters |
| `OPERATOR_NAME`, `SUPPORT_EMAIL` | Shown on the privacy page. Mistake reports go to this address |
| `INVITE_CODE` | At least 8 letters and digits. See below |
| `APP_NAME` | The product's name. It's "Capsules" until you set this |
| `MAX_STUDENTS` | Optional. New students are turned away after 200 |

Until the needed ones are set, the site shows a list of what's missing.

**Invite testers** with a link that ends in `?in=` and your invite code, such as `https://YOUR-SITE/?in=CODE`. They see every capsule, and the ones a teacher hasn't checked say so. Everyone else sees only the capsules marked `Status: reviewed`. Change the code to close the links you've shared.

To host it elsewhere, build `deploy/Dockerfile` from the project root and mount a disk at `/data`. Run one copy.

## Privacy

There are no names, emails or phone numbers. A student is a random code in a cookie, and the database holds only a scrambled form of it, with quiz answers and the day of each one. Nothing is saved until the student has finished a quiz and said they're old enough.

## Add a course

Make a folder in `content/` with a `course.json` (name, dates, minimum age, units and topics) and one file for each subtopic. See [content/README.md](content/README.md). The program needs no change.

## Where things are

- `content`: the courses
- `internal/course`: loads them
- `internal/learn`: the rules for what comes next
- `internal/app`: the pages
- `internal/store`: the database
- [docs/user-stories.md](docs/user-stories.md) and [docs/mvp.md](docs/mvp.md): who it's for, and what the first release contains
