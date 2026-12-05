# Ch. 6 — What feels wrong, and the honest limits

**Hat: Red then Black (the discomfort first, the real limits after).**

## Red: what it feels like

Using catalogues and a CLI to run a security assessment feels, at first, like it
is *missing something*. You are used to a human deliverable — a written
assessment, a report, a sign-off. What you get here is a locked Excel workbook
with blank judgement columns and a drift diff. It can feel cold, or even like
the tool is refusing to do the obvious thing. That discomfort is mostly the
difference between *"the tool says the system is fine"* and *"the tool made it
cheap to say whether the system is fine, and I do the saying."* The second is
the honest one, and it is worth keeping the feeling so it stays the honest one.

## Black: the real limits

Separate the discomfort from what is actually not possible with these tools.

- **Nothing here tests a live system.** No verb connects to a cluster or an
  account. `assess` renders the baseline and records a view; the testing that
  fills the judgement columns is yours, done with your own tools and access.
  Anyone who tells you otherwise is over-claiming the toolchain.
- **The hardening-catalogue fixture now round-trips into `assessment-results`,
  but the full 138-control catalogue has not shipped its owning catalog yet.**
  As chapter 4 showed, `findings` fails closed on a control-id it cannot tie to
  a catalog — which is why the repo ships
  `data/work/kubernetes-hardening.catalog.oscal.json`, owning the fixture's
  `cis-*` / `sh-*` control-ids, so the filled hardening workbook lands in AR the
  same way the ISM one does. The honest remainder: that catalog covers the
  fixture slice this pack demonstrates on; the **full** hardening baseline still
  needs its real-source owning catalog (a cloud-services-OSCAL artefact from the
  same generation step) before documented commands on the full catalogue close
  the loop. And an AR is a record of a *specific* assessment — place it with the
  assessed project or its compliance report, never in this toolchain repo.
- **A catalogue component is not a verdict on your deployment.** The fact that
  `aws-kms` supports key-management controls says nothing about your KMS estate.
  The catalogue is upstream and authoritative about *itself*; it is silent about
  your instance, and cannot be wrong about it because it makes no claim about
  it.
- **The register-vs-IaC drift signal is a symptom, not a cause or a verdict.**
  `components` names where your governed set and the IaC disagree. Deciding
  what that means — retired system, unadopted workload, evidence now pointing
  at the wrong resource — is your call.
- **The catalogues are inventory of support, not a security score.** AWS, Azure
  and GCP each carry hundreds of components that say "this service can support
  these controls." A high count is a wide catalogue, not a secure estate.

## Where that leaves you

The limits are real, but they are the *right* limits: the toolchain refuses to
assert what it cannot test (satisfaction) and refuses to mint findings it cannot
tie to a catalog (the `findings` fail-closed). Neither is a defect. They are the
same honesty contract as the locked/editable workbook split, expressed where it
matters most. Your value in this workflow is exactly the part the limits
protect: the human judgement the tools record but never replace.

<!-- pack-nav -->
---
**Previous:** [← Ch. 5 — The living surface: drift against your infrastructure](05-components-drift.md) · **Next:** [Ch. 7 — What this buys you →](07-benefits.md)
<!-- /pack-nav -->
