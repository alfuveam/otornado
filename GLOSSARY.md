# O Tornado

Authoring, publication, and research context for meteorological reports, ENSO monitoring, and community evaluation surveys.

## Language

### Reports and Templates

**Report**:
A multi-page meteorological document authored by a **User**, written from scratch or derived from a **Template** in one or more language versions.
_Avoid_: PDF, article, post

**Report Page**:
An ordered unit of content within a **Report**, grouped under optional section and subsection titles for a specific language version.
_Avoid_: Slide, sheet

**Template**:
A reusable, public document pattern captured as a snapshot of pages, paper dimensions, and **Skill**s so later edits to its source **Report** never alter the pattern.
_Avoid_: Model, preset, boilerplate

**Template Version**:
An immutable, numbered snapshot of a **Template** recorded on every edit, publish, or restore so authors can review history and roll back.
_Avoid_: Revision, backup

**Working Draft**:
A private **Report** linked to a **Template** whose pages, metadata, and **Skill**s are edited before publishing the next **Template Version**.
_Avoid_: Staging report, temp copy

**Skill**:
A customizable AI writing instruction attached to a **Template** or **Report**, optionally scoped to a single language version.
_Avoid_: Prompt, macro

### Surveys

**Survey Template**:
An editable questionnaire definition from which public **Survey Access** invitations are published.
_Avoid_: Form, questionnaire draft

**Survey Access**:
A published invitation for a **Survey Template** identified by a shared access code, with a version hash and an active validity window.
_Avoid_: Invite link, campaign

**Survey Participant**:
An anonymous respondent who enters a **Survey Access**, receives an immutable snapshot of its definition and version, gives consent, and submits answers.
_Avoid_: Respondent, user, tester

**Survey Event**:
An immutable telemetry record capturing a **Survey Participant**'s interaction with a question during a survey session.
_Avoid_: Log, analytics hit

### Climate Monitoring

**El Niño Index**:
A dated ENSO climate observation recording Niño 1+2, Niño 3, Niño 3.4, Niño 4, ONI, and SOI measurements alongside status, intensity, and trend.
_Avoid_: Climate metric, weather reading

**El Niño News**:
A curated meteorological news item categorized by region and source to contextualize **El Niño Index** conditions.
_Avoid_: Bulletin, feed item

### Access and Moderation

**User**:
A person with an account who can author **Report**s, collaborate as a **Report Editor**, or administer the site according to their **Staff Ability** entries.
_Avoid_: Member, author, account

**Report Editor**:
A **User** granted collaborative editing access to a **Report** they did not create.
_Avoid_: Collaborator, co-author

**Staff Ability**:
A revocable permission (owner, admin, moderation, content or auditor) that lets a **User** administer part of the site; one **User** may hold several.
_Avoid_: Role, permission level, group

**Staff Change**:
A recorded administrative action, with the values before and after it, that can be undone while nobody has changed the same data since.
_Avoid_: Log entry, audit event
