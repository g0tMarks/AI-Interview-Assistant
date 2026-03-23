# Microviva — Master Plan

## Authenticating Student Thinking in the Age of AI

Microviva is an AI-assisted assessment platform designed to help educators verify student understanding and authorship in a world where generative AI can easily produce high-quality written work.

Rather than attempting to detect AI usage, Microviva focuses on **evidence of thinking**. It combines writing baseline analysis, authorship consistency reasoning, and targeted micro-viva conversations to help teachers confirm that submitted work reflects a student's own understanding.

This document provides the **10,000-foot overview** of the system, including:

- why the product exists  
- who it serves  
- what success looks like  
- the guiding principles behind the platform 

---

# 1. The Problem

Generative AI has fundamentally changed written assessment.

Students can now generate essays, reports, and explanations that are:

- grammatically correct  
- conceptually structured  
- stylistically polished  

Traditional academic integrity tools attempt to solve this by **detecting AI usage**.

However this approach has major limitations:

- AI detectors are unreliable  
- False positives damage trust  
- Detection tools cannot prove authorship  
- The arms race between detectors and models is unwinnable  

More importantly:

**The real problem is not AI use.  
The real problem is verifying student thinking.**

Teachers need to answer a simple question:

> Does this work genuinely represent this student’s understanding?

Existing systems do not provide a reliable or defensible way to answer that question.

---

# 2. A New Reality: AI is Part of the Learning Environment

AI is rapidly becoming a normal part of the learning process.

Different assessments allow different levels of AI assistance.

In some tasks:

- AI may be prohibited.

In others:

- AI may be used for brainstorming.
- AI may assist drafting.
- AI may be part of collaborative knowledge work.

The challenge for educators is not simply preventing AI use.

The challenge is designing assessments where **student thinking remains visible and verifiable**.

Microviva supports this by incorporating an **AI Assistance Level** into the assessment workflow.

---

# 3. AI Assistance Levels in Assessment

Before authorship comparison occurs, teachers specify the **AI Assistance Level** for the task.

This concept is inspired by research such as the *AI Assessment Scale* developed by Leon Furze and collaborators.

The scale recognises that AI can play different roles in learning depending on the design of the assessment.

Microviva incorporates a similar framework.

### Example AI Assistance Levels

| Level | Description |
|------|-------------|
| **Level 1 — No AI** | AI tools are not permitted |
| **Level 2 — AI Planning** | AI may be used for brainstorming or planning |
| **Level 3 — AI Collaboration** | AI may assist drafting but students must significantly edit |
| **Level 4 — AI Co-Creation** | AI can act as a collaborative writing partner |
| **Level 5 — AI Exploration** | AI may generate content and the student evaluates or critiques it |

The selected level provides **context for the authorship analysis system**.

Instead of asking:

> Is this writing identical to the student's baseline?

Microviva asks:

> Is this writing consistent with the student’s baseline **given the level of AI assistance permitted for this task?**

This allows the system to interpret differences appropriately.

---

# 4. The Core Idea

Microviva reframes the authorship problem.

Instead of asking:

> “Was AI used?”

Microviva asks:

> “Is this work consistent with this student’s demonstrated thinking?”

The platform builds **longitudinal writing profiles** for students using supervised in-class writing samples.

When new work is submitted, Microviva analyzes the submission relative to the student’s established writing patterns.

If significant differences appear, the system recommends a **micro-viva** — a short oral conversation designed to confirm conceptual ownership.

This creates a closed loop:

baseline writing
↓
submission comparison
↓
context-aware authorship reasoning
↓
micro-viva follow-up
↓
teacher judgement


Microviva does not replace teacher judgement.

It **supports it with structured evidence**.

---

# 5. Who Microviva Is For

Microviva is designed primarily for **secondary schools (Years 7–12)** and the educators responsible for assessing student learning.

## Teachers

Teachers need tools that help them:

- verify student understanding
- investigate suspicious submissions
- confidently assess work completed outside the classroom
- maintain academic integrity without relying on unreliable detection tools

Microviva provides structured insight without requiring teachers to become AI experts.

---

## Faculty Leaders

Heads of department and curriculum leaders need systems that:

- scale across classes
- align with assessment policy
- support consistent integrity practices
- reduce time spent investigating suspected misconduct

Microviva creates a transparent, auditable workflow for authenticity verification.

---

## School Leadership

School leadership teams are increasingly concerned about:

- academic integrity
- AI use in assessment
- maintaining trust in grades

Microviva offers a constructive alternative to bans and detection systems.

It enables schools to **adapt assessment practices to the AI era**.

---

# 6. Product Vision

Microviva aims to become the **assessment integrity infrastructure for AI-era education**.

The platform brings together **three core systems** today, with a **fourth planned capability** for later phases.

---

## 1. Writing Baseline Profiles

Students produce supervised writing samples during class.

Microviva analyzes these samples to build a **baseline writing fingerprint** that captures patterns such as:

- sentence structure
- vocabulary usage
- stylistic markers
- error patterns
- argument structure

These baselines provide the reference point for authorship comparisons.

---

## 2. Context-Aware Authorship Analysis

When a student submits an assignment, Microviva compares the work to their baseline profile.

The system analyzes:

- stylistic consistency
- structural differences
- semantic distance
- feature deviations

Importantly, these comparisons are interpreted **in light of the AI Assistance Level chosen for the assessment**.

The output is not an “AI probability.”

Instead, Microviva produces a **structured explanation of observed differences**.

---

## 3. Micro-Viva Conversations

If discrepancies appear, Microviva can generate **targeted viva questions**.

A micro-viva is a short oral conversation (2–5 minutes) where the student explains their reasoning.

The goal is not interrogation.

It is to confirm conceptual understanding.

Microviva helps generate questions that focus on the most important parts of the student's submission.

---

## 4. Scaffolded, Observable AI Workspace *(planned)*

When the **AI Assistance Level** for a task permits AI use (for example planning, collaboration, or co-creation), schools need ways to keep **student judgment and process** visible—not only the finished document.

In a later phase, Microviva may offer an **optional in-platform workspace** where students are **coached on how to use AI well** in ways that match the level their teacher has set. For example, a guided experience could help a student draft an essay with AI: suggesting prompts, explaining boundaries, and prompting reflection—always **grounded in the task’s permitted level**, not generic “chatbot tips.”

The workspace would **capture an evidence trail** intended for teacher review, such as:

- prompts the student issued  
- model outputs they **accepted** or **rejected**  
- short rationales or notes where the student documents **why** they kept, changed, or discarded material  

That trail would be presented to teachers as **structured context** alongside the submission and existing authorship insights—**explainable and observable**, not a hidden score. It supports interpretation when higher assistance levels make large stylistic drift **expected** by design.

**Scope and trust.** This capability is strongest when drafting happens **in-platform**; work done entirely in external tools cannot be fully observed without separate import or policy choices. Schools and students need **clear transparency** about what is logged, who can see it, and how it supports formative learning and fair assessment—so the feature reads as **policy-aligned coaching**, not surveillance.

Microviva still **does not replace teacher judgement**; it would offer **optional infrastructure** for verifying thinking when AI is part of the task by design.

---

## 5. LMS Integrations (reduce teaching overhead)

Microviva is designed to fit into existing school workflows by integrating with common LMS systems.

The goal is to reduce complexity and effort for teaching staff by supporting practical “day-to-day” tasks, such as:

- importing course context (where supported)
- connecting assignment submissions to Microviva assessments
- returning teacher-facing results in a workflow-aligned way

As the core product is validated in schools, Microviva can expand into integrations for common LMS platforms (for example SEQTA, Google Classroom, Canvas, etc.).

---

# 7. What Success Looks Like

Microviva succeeds when:

### Teachers regain confidence in assessment

Teachers should feel able to say:

> “I know this student understands their work.”

---

### AI stops being a threat to assessment

Instead of banning AI, schools can adopt **verification workflows** that maintain integrity.

---

### Micro-vivas become normal practice

Short oral follow-ups become a standard part of authentic assessment.

---

### Schools trust the system

The platform must produce insights that are:

- explainable
- evidence-based
- transparent
- respectful of teacher judgement

---

### Microviva defines a new category

The long-term ambition is for Microviva to define a new category:

**AI-Era Assessment Integrity Platforms**

---

# 8. Guiding Principles

## Teacher judgement is central

Microviva does not make disciplinary decisions.

Teachers remain responsible for interpreting evidence.

---

## Avoid AI detection framing

Microviva does not claim to detect AI usage.

Instead it focuses on **authorship consistency and conceptual understanding**.

---

## Evidence over probability

Outputs should emphasize:

- observed differences
- reasoning
- context

rather than opaque probability scores.

---

## Pedagogy first

Technology should support good assessment practice.

Microviva encourages:

- baseline writing tasks
- reflective assessment
- oral explanation of thinking

---

## Workflow over analytics

Teachers do not want dashboards.

They want tools that integrate into existing assessment workflows.

Microviva prioritizes actionable recommendations.

---

# 9. System Architecture Overview

At a high level the system consists of three layers.

Frontend (Next.js)
↓
Backend API (Go / Chi)
↓
AI Services
↓
LLM Providers


The backend manages:

- authentication
- assessment workflows
- data persistence
- orchestration of AI analysis

AI services perform:

- stylometric feature extraction
- embedding comparisons
- reasoning generation
- interview question generation
- *(planned)* guided-workspace coaching, capture of interaction traces, and teacher-facing summaries of student AI use within a task

For detailed architecture see:

**architecture.md**

---

# 10. Development Strategy

## Stage 1 — Internal Validation

Build a working system that:

- stores writing samples
- builds baseline profiles
- compares submissions
- produces authorship insight reports

Test the system with real classroom data.

Goal: validate usefulness for teachers.

---

## Stage 2 — Micro-Viva Integration

Add:

- targeted viva question generation
- viva transcript analysis
- conceptual alignment assessment

Goal: close the authorship verification loop.

---

## Stage 3 — School Pilots

Deploy Microviva in a small number of partner schools.

Focus on:

- teacher feedback
- workflow usability
- policy alignment

Goal: confirm real-world value.

---

## Stage 4 — Productisation

Develop:

- teacher dashboards
- reporting tools
- LMS integrations (SEQTA, Google Classroom, Canvas, etc.) after the core product has been validated
- security features

Goal: launch Microviva as a commercial SaaS platform.

---

## Stage 5 — Scaffolded AI Workspace *(planned)*

After the core verification loop is validated in schools, explore an **optional in-platform workspace** aligned to each task’s **AI Assistance Level**.

Deliverables would include:

- student-facing guided experiences (for example coaching around drafting, prompting, and revision within policy)  
- structured capture of prompts, outputs, accept/reject decisions, and student reasoning where collected  
- teacher-facing views that surface this **process evidence** next to submissions and existing authorship insight  

Goal: when AI use is **permitted by design**, make **judgment, iteration, and compliance with the level** easier for teachers to see and discuss—without collapsing that responsibility into automated decisions.

---

# 11. Relationship to Other Documents

This document provides the **strategic overview**.

More detailed documentation lives elsewhere:

| Document | Purpose |
|--------|--------|
| **architecture.md** | Current system architecture |
| **design_guidelines.md** | Engineering principles and implementation decisions |
| **next-steps-plan.md** | Development roadmap and task tracking |
| **schema.sql** | Database schema |

---

# 12. Long-Term Vision

Education is entering a new phase.

AI will increasingly assist students in generating written work.

This does not mean assessment must collapse.

Instead, assessment must evolve.

The future of assessment will emphasize:

- thinking
- reasoning
- explanation
- authorship
- **observable process**—how students revise, choose, and justify their work, including **policy-bound use of AI** where schools allow it
- **scaffolded AI literacy**, where platforms help students learn to collaborate with tools responsibly rather than only policing outputs

Microviva is an attempt to build the infrastructure for that future.