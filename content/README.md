# Content

Each course has a folder. Each subtopic is one file, with its three levels, and every level has an explanation, another way to explain it, and two quizzes.

## For the reviewing teacher

Every file says "draft, not yet reviewed" at the top. Claude wrote them, so please read them as you would a new colleague's work.

In the quizzes, `[x]` marks the right answer, and the reason for each answer is in italics below it. Check that:

1. Every fact is right and matches what the exam expects.
2. Exactly one answer is right, and no other answer could be defended.
3. The level is right: *Basics* is recognizing an idea, *Standard* is telling it apart from others, *Exam level* is using it in a new situation.
4. Nothing important is missing, and the wording suits a teenager.

To correct something, open the file on GitHub, press the pencil and edit it, or send your notes in any form. When a file is right, change its status line to `Status: reviewed`.

## Checking the files

`go run ./cmd/checkcontent` finds missing parts, questions without exactly one right answer, and terms that College Board says aren't on the exam (`not-on-exam.txt`). It also shows how much is written. It can't tell whether a fact is true. That's the teacher's job.

## Where new drafts come from

[capsule-generator](https://github.com/pkwdenterprise/capsule-generator) writes drafts to S3. To bring them here, open *Actions > Import drafts > Run workflow* on GitHub. It opens a pull request with only the subtopics that aren't here yet, so corrections are never overwritten. The app uses the files in this repo, not the drafts on S3.
