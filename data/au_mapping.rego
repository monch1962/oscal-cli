package au.mapping

import rego.v1

# ---------------------------------------------------------------------------
# OSCAL-for-Australia overlay policy: decides, from a control's AU props, which
# framework obligations THAT control contributes to. The same ISM control can
# map to several frameworks at once (traceability without duplication).
#
# Honesty rule: a mapping means a control *contributes to / overlaps with* an
# obligation. It never means the control *satisfies* the framework. That call
# belongs to the assessor and the authorising officer, on evidence.
#
# values(name): split a comma-joined prop value into a set.
#
# Prop names here use the toolchain's internal shorthand (`au:regulator`). On the
# wire those props are emitted as name `regulator` in the namespace
# https://github.com/monch1962/oscal-cli/ns/au, because OSCAL prop names may not
# contain a colon; the mapping layer hands the policy the shorthand form.
# ---------------------------------------------------------------------------
values(name) := {v |
	p := input.control.props[_]
	p.name == name
	v := trim_space(split(p.value, ",")[_])
	v != ""
}

# --- APRA CPS 234 (information security) ------------------------------------
# Any control an APRA-regulated entity must evidence: regulators include apra,
# or the control carries an APRA notification obligation.
maps contains "apra-cps234" if {
	values("au:regulator")["apra"]
}

# --- SOCI CIRMP (critical infrastructure risk management) ------------------
# Controls tagged to a SOCI sector, or carrying a CIRMP applicability tag.
maps contains "soci-cirmp" if {
	values("au:sector")["energy"]
}

maps contains "soci-cirmp" if {
	values("au:sector")["transport"]
}

maps contains "soci-cirmp" if {
	values("au:sector")["finance"]
}

maps contains "soci-cirmp" if {
	values("cirmp:applicable")["enhanced"]
}

# --- PSPF (Protective Security Policy Framework) ---------------------------
# Government data-handling: any control carrying an AU classification is in
# scope of the PSPF's Information/Technology domains.
maps contains "pspf" if {
	input.control.props[_].name == "au:classification"
}

# --- Essential Eight (maturity reporting) ----------------------------------
# Controls carrying an Essential Eight applicability support EE maturation.
maps contains "essential-eight" if {
	values("au:essential-eight")[_]
}

# ===========================================================================
# Additional Australian frameworks (2026 expansion).
#
# Support class per framework, as decided in the six-hats analysis:
#   B = overlay-mappable (obligations map onto ISM controls; identity in props)
#   C = metadata-only (clocks/thresholds carried as props on assessment results)
# A framework is never claimed as "satisfied" by the presence of a tag.
# ===========================================================================

# --- Privacy Act 1988 / APPs + Notifiable Data Breaches scheme (OAIC) ------
# Carry the specific APP the control supports (app11 = security of personal
# information, app8 = cross-border disclosure, app1-adm = automated decision
# transparency), or tag the control to the OAIC as regulator.
maps contains "privacy-apps" if {
	values("au:privacy")[_]
}

maps contains "privacy-apps" if {
	values("au:regulator")["oaic"]
}

# --- APRA CPS 230 (operational risk) ---------------------------------------
# CPS 230 revoked CPS 231 (outsourcing) and CPS 232 (business continuity) on
# 1 July 2025. Map at obligation level, never control-to-control: tag the
# critical operation a control supports, or the APRA regulator generally.
maps contains "apra-cps230" if {
	values("au:regulator")["apra"]
}

maps contains "apra-cps230" if {
	values("au:critical-operation")[_]
}

# --- Cyber Security Act 2024 (reporting + device standards) ----------------
# Metadata-only: ransomware-payment reporting (72h) and the smart-device
# security standards are deadlines/technical rules, not an ISM control set.
maps contains "cyber-security-act" if {
	values("au:incident-reporting")[_]
}

maps contains "cyber-security-act" if {
	values("au:device-standard")[_]
}

# --- State / territory public-sector frameworks ----------------------------
# Six states and two territories, each an ISM/E8-derived control set with a
# local governance wrapper. The overlay is a jurisdiction label, not a
# translation: au:jurisdiction carries the state/territory code.
maps contains "nsw-csp" if {
	values("au:jurisdiction")["nsw"]
}

maps contains "vic-vpdss" if {
	values("au:jurisdiction")["vic"]
}

maps contains "qld-is18" if {
	values("au:jurisdiction")["qld"]
}

maps contains "sa-sacsf" if {
	values("au:jurisdiction")["sa"]
}

maps contains "wa-csp" if {
	values("au:jurisdiction")["wa"]
}

maps contains "tas-csp" if {
	values("au:jurisdiction")["tas"]
}

maps contains "act-csp" if {
	values("au:jurisdiction")["act"]
}

maps contains "nt-csp" if {
	values("au:jurisdiction")["nt"]
}

# --- Defence Security Principles Framework (DSPF) / DISP -------------------
# Public (OFFICIAL) portion only: the full DSPF sits behind the DISP member
# portal and must not be reconstructed from public fragments.
maps contains "defence-dspf" if {
	values("au:regulator")["defence"]
}

# --- Hosting Certification Framework (HCF) ---------------------------------
# Certification is granted by DTA after an IRAP assessment. The tag records
# provenance (certified / assured / strategic); it never asserts the tool
# performed the certification.
maps contains "hosting-certification" if {
	values("au:hosting")[_]
}

# --- My Health Records Act 2012 (s75 participation obligations) ------------
# Security obligations for registered healthcare provider organisations.
maps contains "my-health-records" if {
	values("au:health-record")[_]
}

# --- Digital ID Act 2024 + Digital ID (Accreditation) Rules 2024 -----------
# Identity-proofing, biometric and accessibility requirements that have no
# ISM equivalent; the overlay points at the accreditation control set.
maps contains "digital-id" if {
	values("au:digital-id")[_]
}

# --- Australian AI guidance (NAIC Guidance for AI Adoption / DTA policy) ---
# Regenerate from the current practice list when the guidance changes; the
# 2024 Voluntary AI Safety Standard was superseded in October 2025.
maps contains "au-ai-guidance" if {
	values("au:ai-practice")[_]
}

# --- TEQSA Higher Education Standards Framework (cyber guidance) -----------
maps contains "teqsa" if {
	values("au:sector")["education"]
}

# --- SOCI Systems of National Significance (Enhanced Cyber Security Ops) ---
# Four obligations inside the SOCI framework: incident response plans, cyber
# exercises, vulnerability assessments, and system information for the
# near-real-time threat picture.
maps contains "soci-sons" if {
	values("au:sons")[_]
}

# --- AESCSF (AEMO energy-sector cyber security framework) ------------------
# The AESCSF catalog ships in data/aescsf/; this tag links an ISM control's
# contribution to the energy-sector maturity practices.
maps contains "aescsf" if {
	values("au:sector")["energy"]
}

maps contains "aescsf" if {
	values("au:aescsf")[_]
}
