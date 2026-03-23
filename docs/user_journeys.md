# Microviva — User Journeys

This document maps the core user journeys for Microviva. **MVP** covers two primary user groups:

- Teachers
- Students

**School administrators** are planned for a **future version** of the app (not in MVP). Administrator journeys and navigation below are kept as a forward-looking reference.

It is intended to clarify:

- step-by-step flows
- navigation and screen progression
- feature usage across roles
- where key product decisions appear in the experience

This is a product-facing document, not a technical spec. For implementation details, see `architecture.md`, `next-steps-plan.md`, and later `design_guidelines.md`.

---

# 1. Product Roles

## Teachers
Teachers create classes, configure assessments, upload baseline and assessment artefacts, run authentication analysis, review insights, and optionally conduct or launch micro-vivas.

## Students
Students log in, view assigned interviews or viva tasks, submit work where relevant, and complete micro-viva conversations.

## School administrators *(future version — not in MVP)*
School administrators manage school-level settings, staff access, policy defaults, assessment governance, and reporting. This role and its product surface are **out of scope for MVP**; teachers and students carry the full MVP experience.

---

# 2. Core Product Navigation Model

At a high level, the product navigation should centre around role-specific home dashboards.

## Teacher Navigation
Primary areas:

- Dashboard
- Classes
- Assessments
- Baselines
- authentication Reviews
- Interviews / Micro-vivas
- Reports
- Settings

## Student Navigation
Primary areas:

- Home
- My Tasks
- My Interviews
- My Submissions
- Support / Instructions
- Profile

## School administrator navigation *(future version — not in MVP)*
Primary areas (for when this role ships):

- Dashboard
- Staff
- Classes
- School Policy
- Assessment Settings
- Reporting
- Integrations
- Settings

---

# 3. Teacher User Journeys

# Journey T1 — Teacher Registers and Creates Their First Class

## Goal
A new teacher creates an account, sets up their workspace, and creates the first class.

## Entry Point
Landing page → Sign up

## Flow

### Step 1 — Register
Teacher enters:

- name
- school email
- password or SSO

System creates teacher account.

### Step 2 — Verify account
Teacher verifies email or signs in via approved SSO provider.

### Step 3 — First-time orientation
Teacher sees a single orientation screen that explains what Microviva is and what they'll do first. No multi-question wizard.

If the teacher's school email domain matches an existing school workspace, the system surfaces this automatically and prompts them to request access or join — it does not ask "are you part of an existing school workspace?" as a freeform question.

Subject and year level preferences are collected progressively inside the first class creation and assessment flows, not upfront.

### Step 4 — Arrive at Teacher Dashboard
Dashboard shows a single, primary recommended next action based on where the teacher is in setup:

- If no class yet: **Create your first class**
- If class exists but no assessment: **Create your first assessment**
- If assessment exists but no baseline: **Build student baselines**

Only one action is surfaced at a time. Secondary actions are available but not foregrounded.

### Step 5 — Create class
Teacher clicks `Create Class` and enters:

- class name
- year level
- subject
- optional class code

### Step 6 — Add students
Teacher chooses one of:

- manual add
- bulk roster upload
- school sync / integration
- invite via class code

### Step 7 — Class created
Teacher lands on Class Overview.

## Navigation Notes
After registration, the system should always drive teachers toward one meaningful first action. The product should not leave them on an empty dashboard with no direction. The dashboard empty state should show what the space will look like when populated — not a blank screen with a single button. Subject and year level should be collected just-in-time inside relevant flows, never as upfront setup.

---

# Journey T2 — Teacher Creates an Assessment

## Goal
Teacher creates an assessment that can later be used for authentication comparison, interviews, or both.

## Entry Point
Teacher dashboard or class page → `Create Assessment`

## Flow

### Step 1 — Start assessment setup
Teacher selects class and clicks `Create Assessment`.

### Step 2 — Set AI Assistance Level
This is the primary decision that shapes the rest of the assessment configuration and is presented first.

Teacher selects where the task sits on the AI assistance spectrum. Each level includes a one-line description of what it means for task design:

- **No AI** — Students complete work without any AI tools
- **AI for planning** — AI may be used for brainstorming or outlining only
- **AI for drafting support** — AI may assist with drafting but the student leads the work
- **AI collaboration** — Student and AI contribute to the output together
- **AI exploration / evaluation** — Student critically evaluates or interrogates AI-generated content

The chosen level is carried forward and displayed throughout the assessment setup and analysis flows.

### Step 3 — Enter core details
Teacher enters:

- assessment title
- subject (pre-populated if set during class creation)
- year level (pre-populated if set during class creation)
- due date
- optional description

### Step 4 — Select assessment mode
Teacher chooses one or more workflows to enable. Each option includes a short description to make the choice clear:

- **Writing baseline only** — Collect supervised samples to build this student's writing profile
- **Authentication comparison** — Compare a submitted assessment against the student's baseline
- **Micro-viva follow-up** — Enable AI-assisted oral follow-up questions after analysis
- **Rubric-driven interview** — Build and run a structured interview from a rubric

### Step 5 — Add rubric or instructions
Teacher either:

- uploads rubric file
- pastes raw rubric text
- creates rubric manually
- skips for later

### Step 6 — Review summary
Teacher sees a summary screen before publishing:

- assessment title, subject, year level, due date
- AI Assistance Level (prominently shown)
- class attached
- workflows enabled
- rubric status

### Step 7 — Publish assessment
Teacher publishes or saves as draft. Published assessments can be edited until the first student submission is received.

## Navigation Notes
This flow lives primarily under `Assessments`, but is also accessible from a class page. AI Assistance Level is the first decision in the flow, not a later configuration step — it must be framed as part of assessment design, not as a compliance checkbox.

---

# Journey T3 — Teacher Builds Student Baselines

## Goal
Teacher creates supervised baseline writing profiles for students.

## Entry Point
Class page or assessment page → `Build Baselines`

## Flow

### Step 1 — Choose baseline source
Teacher selects one or more supervised samples:

- in-class writing task
- handwritten scan converted to text
- previous verified classroom writing

### Step 2 — Upload or confirm samples
Teacher uploads files or confirms already stored writing samples.

### Step 3 — Mark verification status
Teacher confirms that these are trusted baseline samples.

### Step 4 — Assign semester / profile window
Teacher selects the relevant semester or time period for the baseline.

### Step 5 — Generate student profiles
System processes each student’s baseline samples and creates writing profiles.

Processing is asynchronous. The teacher sees a progress indicator with an estimated completion time. They do not need to wait on-screen — a notification is sent when processing is complete. The teacher can leave this screen and return to the dashboard.

If processing fails for any student’s samples, the system surfaces this with a specific reason (e.g., file format unsupported, insufficient text length) and a suggested action.

### Step 6 — Review baseline completeness
Teacher sees status by student:

- **Ready** — Sufficient samples processed; baseline is usable
- **Needs more samples** — Some samples processed but confidence is low; more are recommended
- **Low-confidence baseline** — Samples were processed but may not reliably represent the student’s writing
- **No verified baseline** — No samples uploaded or confirmed for this student
- **Processing failed** — An error occurred; see reason and retry option

### Step 7 — Remediate incomplete baselines
For any student not showing **Ready**, the teacher sees a contextual action:

- **Request student submission** — Prompts a classroom writing task to collect missing samples
- **Upload additional samples** — Teacher uploads more verified writing
- **Mark as acknowledged** — Teacher confirms they are aware and accepts the limitation for this assessment cycle

### Step 8 — Confirm baseline set
Teacher confirms the baseline set is ready to use for the current semester or assessment cycle.

## Navigation Notes
This should be available under both `Baselines` and individual class/assessment flows. Teachers should be able to build baselines once, then reuse them across multiple assessments in the same semester. Baseline completeness status should also be surfaced as a summary indicator on the Class Overview page.

---

# Journey T4 — Teacher Uploads or Reviews Student Submission for authentication Analysis

## Goal
Teacher compares a submitted assessment against a student baseline.

## Entry Point
Assessment page → `Run Authentication Analysis`

## Flow

### Step 1 — Open assessment
Teacher enters the relevant assessment workspace.

### Step 2 — View submission list
Teacher sees students and status:

- submitted
- baseline ready
- no baseline
- analysis pending
- reviewed

### Step 3 — Select a submission
Teacher opens an individual student submission or bulk-selects multiple submissions for batch analysis.

**Single submission:** Teacher opens a student's submission directly.

**Bulk analysis:** Teacher selects multiple students and initiates analysis for all. Results are queued and processed asynchronously. The teacher sees a progress view showing how many analyses are complete, pending, or require attention. They can leave the screen and return when processing is finished; a notification is sent on completion. Results are reviewable individually from the queue.

### Step 4 — Run analysis and view result
Context is displayed inline at the top of the analysis result screen — not as a separate confirmation gate. The header shows:

- assessment title and AI Assistance Level
- baseline profile used and its confidence level
- submission date

System then shows the structured result:

- **Overall discrepancy level** — a clear signal, not a score
- **Observed differences** — specific linguistic and stylistic findings
- **Context-aware interpretation** — what the AI Assistance Level means for interpreting those differences
- **Suggested next step** — one primary recommendation:
  - No action needed
  - Reflection suggested
  - Micro-viva recommended

### Step 5 — Decide what to do next
Teacher chooses:

- mark as reviewed
- request reflection
- launch micro-viva
- add notes
- escalate for follow-up

## Navigation Notes
The analysis view must feel like an assessment workflow, not a forensic dashboard. Teachers should be guided toward action, not buried in raw metrics. Context (baseline used, AI level, submission date) surfaces inline — it is reference information that supports interpretation, not a confirmation gate before the results appear.

---

# Journey T5 — Teacher Launches a Micro-viva Follow-up

## Goal
Teacher uses the platform to initiate a targeted oral follow-up after authentication analysis.

## Entry Point
Authentication analysis result → `Launch Micro-viva`

## Flow

### Step 1 — Review recommendation
Teacher sees why a viva is recommended.

### Step 2 — Generate viva questions
System generates targeted questions based on:

- submission content
- baseline comparison
- rubric or task expectations
- AI Assistance Level

### Step 3 — Review / edit questions
Teacher can:

- accept generated questions
- edit wording
- remove questions
- add their own

### Step 4 — Choose delivery method
Teacher chooses from three options. Each option includes a one-line explanation of when it is appropriate:

- **Live in-class micro-viva** — Best when the teacher wants to conduct the viva in person during a lesson. Teacher leads the questions directly.
- **Student self-completed oral response** — Best for asynchronous follow-up. Student receives the task on their dashboard and records or types responses independently.
- **Scheduled teacher-led follow-up** — Best when a dedicated time needs to be arranged. Teacher books a session and the student is notified with instructions in advance.

### Step 5 — Assign or start viva
If asynchronous, system sends task to student.
If live, teacher begins session immediately.

### Step 6 — Record outcomes
System stores:

- transcript or response
- conceptual alignment notes
- teacher observations
- outcome recommendation

### Step 7 — Final teacher decision
Teacher records one of:

- authentic confirmed
- authentic with support
- follow-up required
- further review needed

## Navigation Notes
Micro-viva should sit naturally inside the authentication review journey, not as a separate disconnected module.

---

# Journey T6 — Teacher Creates and Runs a Rubric-driven Interview

## Goal
Teacher creates a full interview flow from a rubric.

## Entry Point
An assessment page with the Rubric-driven interview mode enabled → `Create Interview`

Rubric-driven interviews are always connected to a specific assessment. The interview is created from within the assessment workspace, not as a standalone tool. The `Interviews` section of the navigation provides a library view of all interview templates and assigned interviews across assessments, but creation always originates from an assessment.

## Flow

### Step 1 — Upload or select rubric
Teacher uploads a rubric or selects an existing one from their library.

### Step 2 — Parse rubric
System extracts criteria and generates a suggested question plan based on the rubric structure.

### Step 3 — Review and edit
Teacher edits:

- criteria
- interview instructions
- questions
- branch logic

### Step 4 — Preview interview as student
Before saving, the teacher can preview the interview exactly as the student will experience it — stepping through each question in sequence. This allows the teacher to verify tone, question clarity, and flow before assigning.

### Step 5 — Save as reusable interview template
Teacher saves the plan as a reusable interview template that can be assigned to the same assessment in future semesters or used as the basis for a new one.

### Step 6 — Assign interview
Teacher selects:

- one student
- a group
- entire class

### Step 7 — Student completes interview
Student receives the task on their dashboard and completes the interview through the interview interface (see Journey S3 for the full student experience).

### Step 8 — Review results
Teacher views:

- transcript
- evaluation summary
- criterion evidence against the rubric
- suggested next steps

## Navigation Notes
Rubric-driven interviews always belong to a specific assessment. The canonical home for creating and managing interviews is the assessment workspace. The `Interviews` navigation item provides a cross-assessment library view — a place to browse, copy, and manage existing templates — but not the creation entry point.

---

# Journey T7 — Teacher Reviews Results Across a Class

## Goal
Teacher gets a class-wide view of progress, authentication reviews, and follow-up needs.

## Entry Point
Proactive: Notification or dashboard alert → Class results view

Direct: Class page or Reports → `View Results`

## Flow

### Step 0 — Proactive surface (before the teacher navigates here)
The system sends a notification or surfaces a dashboard alert when:

- one or more students have a viva recommendation that has not yet been acted on
- a class has outstanding unreviewed analyses above a defined threshold (e.g., more than 3)
- a follow-up task assigned to a student has gone unsubmitted past its due date

The teacher does not need to go looking. The dashboard signals what needs attention.

### Step 1 — Open class results
Teacher arrives at class results, either from a notification or by navigating directly. Chooses class and assessment if not pre-selected from a notification.

### Step 2 — View summary table
Teacher sees per-student status:

- submission received
- baseline ready
- authentication reviewed
- viva completed
- final decision recorded

### Step 3 — Filter results
Teacher filters by:

- no baseline
- analysis pending
- viva recommended
- review unresolved
- complete

### Step 4 — Open student record
Teacher clicks into any student to review details.

### Step 5 — Export or report
Teacher chooses from two export types:

- **Teacher summary** — Full detail export including analysis results, viva outcomes, and teacher decisions. For personal records or school file.
- **Pastoral summary** — A simplified export that shows workflow status and final decisions only, without exposing authentication analysis detail or AI comparison language. Intended for sharing with a head of year, pastoral lead, or support staff.

## Navigation Notes
Teachers need fast triage. The class-level reporting view should help them move from overview to action quickly. The system should not require teachers to seek out problems — it should surface them. Notifications and dashboard signals are a core part of this journey, not an optional feature layer.

---

# 3a. Cross-cutting Design Requirements for Teacher Journeys

These requirements apply across all teacher journeys. They are not specific to one flow and must be addressed in design and implementation.

---

## Empty States

Every teacher-facing screen must have a designed empty state — the view shown before any data exists. Empty states are not blank screens. They communicate what the space is for, what the teacher should do next, and ideally show a visual preview of what the populated state will look like.

Key empty states to design:

- **Teacher Dashboard** — No classes yet. Show the Create Class action with a brief description of what comes next.
- **Class Overview** — Class exists but no students yet. Show the student import options.
- **Assessment List** — No assessments created. Show Create Assessment with a one-line description.
- **Baseline Builder** — No baseline samples uploaded. Explain what a baseline is and how to collect one.
- **Submission Review** — No submissions received yet. Show due date and submission status.
- **Class Results** — No analysis run yet. Indicate which steps need to be completed first.

---

## Error and Recovery Paths

Every teacher flow must account for failure states, not just success paths. Key scenarios to design explicitly:

- **Baseline upload fails** — Show a specific reason (unsupported file format, file too large, insufficient text length) and a clear retry or alternative action.
- **Baseline processing fails for one or more students** — Show which students are affected and why, with a contextual action per student.
- **Analysis returns no result** — Inform the teacher why (e.g., no baseline available, submission too short) and offer a manual review path.
- **Analysis is inconclusive** — Do not suppress this. Show the result with an appropriate low-confidence indicator and a suggested manual action.
- **Student viva submission is blank or incomplete** — Flag this in the teacher's results view with the ability to reassign or contact the student.

Error messages across all flows should name the problem, explain why it happened where possible, and offer one clear action. They should not use technical language.

---

## Undo and Edit Model

Teachers operating in high-stakes academic contexts will make mistakes. The product must support correction without loss of work.

- **Assessment settings** — Editable at any time before the first student submission is received. After the first submission, core settings (AI Assistance Level, assessment mode) are locked but descriptive fields (title, due date, description) remain editable.
- **Baseline confirmation** — A confirmed baseline set can be revised by the teacher at any point before analysis is run for a given assessment.
- **Published assessments** — Can be unpublished (returned to draft) if no student submissions have been received.
- **Analysis results** — Teacher decisions (mark as reviewed, launch viva, add notes) can be revised at any point before a final decision is recorded.
- **Final decision** — Once recorded, a final decision can be amended by the teacher with a required note explaining the change. The original decision and timestamp are preserved in the audit record.
- **Accidental viva assignment** — A viva task assigned to a student can be cancelled before the student opens it.

---

## Canonical Navigation

Several features are accessible from multiple places in the product. Each feature must have one canonical home — a primary location where it lives — with secondary access points treated as shortcuts, not alternative homes.

| Feature | Canonical home | Shortcut access |
|---|---|---|
| Assessment creation | `Assessments` section | Class page |
| Baseline Builder | `Baselines` section | Class page, Assessment page |
| Authentication analysis | Assessment workspace | Class page |
| Interview creation | Assessment workspace | `Interviews` library (view/copy only) |
| Micro-viva launch | Authentication analysis result | — |
| Class results | Class page | `Reports` section |

When a teacher arrives at a feature via a shortcut, the UI should make clear where the canonical home is — so they can find it independently next time.

---

# 4. Student User Journeys

# Journey S1 — Student Logs In for the First Time

## Goal
Student accesses the platform and reaches their task dashboard.

## Entry Point
Student invitation, class code, direct school link, or SSO

## Flow

### Step 1 — Start sign-in
Student chooses login method:

- school SSO
- class code + email
- magic link

### Step 2 — Verify identity
System verifies student membership in the relevant class or school.

### Step 3 — First-time welcome
Student sees a simple orientation:

- what Microviva is
- what they may be asked to do
- how interviews and micro-vivas work
- privacy / expectations summary

### Step 4 — Arrive at Student Home
Home shows:

- upcoming tasks
- interviews due
- micro-viva follow-ups
- completed tasks

## Navigation Notes
Student navigation must remain minimal and calm. Students should not feel they are entering an investigative system.

---

# Journey S2 — Student Completes a Micro-viva Task

## Goal
Student completes a short oral or written explanation task linked to a submission.

## Entry Point
Student Home or My Tasks → `Complete Micro-viva`

## Flow

### Step 1 — Open assigned task
Student sees:

- assessment title
- instructions
- due date
- expected response type

### Step 2 — Read explanation
Student is told that the micro-viva is a short opportunity to explain their thinking.

### Step 3 — Start viva
Student begins one of:

- text response
- audio response
- interactive interview

### Step 4 — Answer questions
Student responds to the targeted questions.

### Step 5 — Submit
System confirms completion.

### Step 6 — Return to dashboard
Task status updates to complete.

## Navigation Notes
The tone here matters. The product language should communicate reflection and explanation, not suspicion.

---

# Journey S3 — Student Completes a Full Interview

## Goal
Student completes a rubric-driven interview.

## Entry Point
My Tasks or My Interviews → `Start Interview`

## Flow

### Step 1 — Open interview
Student sees the task title and expected duration.

### Step 2 — Begin interview
System presents question one.

### Step 3 — Respond in sequence
Student answers questions; system advances based on branching logic.

### Step 4 — Finish interview
System confirms completion.

### Step 5 — Return to home
Interview appears as completed.

## Navigation Notes
This flow should be highly focused, with minimal distractions and very clear progress cues.

---

# Journey S4 — Student Views Their Task History

## Goal
Student can see what they have completed and what remains outstanding.

## Entry Point
My Tasks or Home

## Flow

### Step 1 — Open task list
Student sees grouped sections:

- To do
- In progress
- Completed

### Step 2 — Open an item
Student views instructions or prior completion status.

### Step 3 — Return to dashboard
Student navigates back to Home or My Tasks.

## Navigation Notes
Students should never see teacher-facing authentication analysis or internal review language.

---

# 5. School administrator user journeys *(future version — not in MVP)*

The journeys in this section describe intended behaviour **after** an administrator role exists in the product. They are **not** MVP requirements.

# Journey A1 — Administrator Sets Up School Workspace

## Goal
Administrator configures the school environment.

## Entry Point
Admin invitation or school onboarding

## Flow

### Step 1 — Register or accept invite
Administrator creates account or joins workspace.

### Step 2 — Verify school ownership / authority
System verifies school domain or approval path.

### Step 3 — Configure school profile
Administrator enters:

- school name
- domain
- year level range
- branding
- contact details

### Step 4 — Set authentication method
Administrator configures:

- SSO
- staff login defaults
- student login method

### Step 5 — Invite staff
Administrator invites teachers and leaders.

### Step 6 — Review setup checklist
System shows setup progress:

- staff invited
- classes synced or ready
- policy defaults set
- integrations configured

## Navigation Notes
The administrator onboarding should feel operational and implementation-focused, not pedagogical.

---

# Journey A2 — Administrator Configures School-wide AI and Assessment Policy Defaults

## Goal
Administrator defines default settings that guide how teachers configure assessments.

## Entry Point
School Policy → `Assessment Defaults`

## Flow

### Step 1 — Open policy settings
Administrator enters policy configuration.

### Step 2 — Define AI Assistance defaults
Administrator sets school-wide options, such as:

- allowed AI Assistance Levels
- naming conventions
- recommended defaults by year level
- whether teachers can override defaults

### Step 3 — Define review workflow defaults
Administrator configures:

- whether teacher review is required after analysis
- whether viva recommendations are automatic or optional
- whether administrator visibility is enabled for unresolved cases

### Step 4 — Save settings
Defaults are applied across the workspace.

## Navigation Notes
This is where research-informed policy meets product controls. It must be powerful but understandable.

---

# Journey A3 — Administrator Monitors Adoption and Usage

## Goal
Administrator tracks whether the school is actually using the system.

## Entry Point
Admin Dashboard

## Flow

### Step 1 — Open dashboard
Administrator sees school-level overview.

### Step 2 — Review adoption metrics
Examples:

- active teachers
- active classes
- assessments created
- baselines generated
- authentication reviews completed
- micro-vivas completed

### Step 3 — Review risk and support signals
Examples:

- classes with no baseline usage
- unresolved follow-ups
- heavy manual review workload

### Step 4 — Take action
Administrator can:

- contact staff
- provide support
- export report
- update defaults

## Navigation Notes
This view should support school implementation and governance, not disciplinary surveillance.

---

# Journey A4 — Administrator Reviews School-level Reporting

## Goal
Administrator can produce summaries for leadership, governance, or implementation reviews.

## Entry Point
Reporting

## Flow

### Step 1 — Select reporting scope
Administrator selects:

- school-wide
- faculty
- year level
- date range

### Step 2 — Generate report
System prepares selected metrics and summaries.

### Step 3 — Export
Administrator exports to PDF, CSV, or internal summary view.

## Navigation Notes
Reports should focus on adoption, workflow completion, and policy alignment rather than student-level accusations.

---

# 6. Shared Workflow Journeys

# Journey X1 — Teacher Invites Student into a Follow-up Workflow

## Goal
Bridge the teacher and student experiences cleanly.

## Flow

### Step 1 — Teacher records follow-up requirement
From analysis result, teacher clicks `Request Follow-up`.

### Step 2 — Student receives task
Student dashboard updates with a new required item.

### Step 3 — Student completes task
Student finishes reflection, viva, or interview.

### Step 4 — Teacher reviews completion
Teacher receives notification and opens result.

### Step 5 — Teacher records final decision
Case is resolved.

---

# Journey X2 — School rollout

## Goal
Show the likely multi-user sequence during a real school launch, with a clear split between **MVP** (no administrator in the product) and a **future version** (central school admin).

## Flow

### MVP — Classroom-led adoption (no administrator role)
1. Teachers onboard: register, create classes, and import students (see T1)
2. Teachers create assessments
3. Teachers upload or confirm baseline writing
4. Students submit work or complete interviews
5. Teachers review authentication analysis
6. Selected students complete micro-vivas
7. Teachers record decisions

### Future version — School-wide rollout (with administrator)
When the administrator role exists, a typical full rollout may add prelude and governance steps:

### Step 1 — Administrator sets up school workspace
### Step 2 — Administrator invites teachers
### Step 3 — Teachers create classes and import students
### Step 4 — Teachers create assessments
### Step 5 — Teachers upload or confirm baseline writing
### Step 6 — Students submit work or complete interviews
### Step 7 — Teachers review authentication analysis
### Step 8 — Selected students complete micro-vivas
### Step 9 — Teachers record decisions
### Step 10 — Administrator monitors adoption and policy alignment

---

# 7. Recommended Product Structure by Screen

## Teacher Screens

- Teacher Dashboard
- Class List
- Class Overview
- Assessment List
- Assessment Setup
- Baseline Builder
- Submission Review
- authentication Analysis
- Micro-viva Builder
- Interview Template Editor
- Results / Reports
- Teacher Settings

## Student Screens

- Student Home
- Task List
- Task Detail
- Interview Screen
- Micro-viva Screen
- Submission Status
- Student Profile

## Administrator screens *(future version — not in MVP)*

- Admin Dashboard
- Staff Management
- School Policy
- Assessment Defaults
- Reporting
- Integrations
- Workspace Settings

---

# 8. Product Sequencing Recommendations

For MVP, not every journey needs to be fully built at once.

## MVP Priority Journeys

### Teacher
- T1 Register and create class
- T2 Create assessment
- T3 Build baseline
- T4 Run authentication analysis
- T5 Launch micro-viva
- T7 Review class results

### Student
- S1 First login
- S2 Complete micro-viva
- S3 Complete interview

### Administrator *(future version — not in MVP)*
Journeys A1–A4 and administrator navigation remain product intent for a later release; they **do not** define MVP scope.

These MVP teacher and student journeys define the core value loop.

---

# 9. Core Value Loop

The core value loop for Microviva should be clear across the whole product:

1. Teacher sets up class and assessment
2. Teacher defines AI Assistance Level
3. Teacher builds or confirms baseline writing
4. Student work is submitted or uploaded
5. System compares submission to baseline in context
6. Teacher receives structured insight
7. Student completes micro-viva if needed
8. Teacher records judgement
9. School gains a defensible authenticity workflow

If the product does this well, it will feel coherent.

If it does not, it will feel like disconnected tools.

---

# 10. Design Intent

The experience of Microviva should feel:

- calm
- professional
- pedagogically grounded
- transparent
- supportive of teacher judgement

It should not feel like:

- a plagiarism detector
- a policing system
- an AI surveillance product

The user journeys above should be used to guide navigation, feature prioritisation, and screen design decisions.
