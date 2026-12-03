package au.mapping

import rego.v1

# ---------------------------------------------------------------------------
# OSCAL-for-Australia overlay policy: decides, from a control's AU props, which
# framework obligations THAT control satisfies. The same ISM control can map to
# several frameworks at once (traceability without duplication).
#
# values(name): split a comma-joined prop value into a set.
#
# Prop names here use the toolchain's internal shorthand (`au:regulator`). On the
# wire those props are emitted as name `regulator` in the namespace
# https://github.com/monch1962/oscal-cli/ns/au, because OSCAL prop names may not
# contain a colon; the mapping layer hands the policy the shorthand form.
# ---------------------------------------------------------------------------
values(name) := {trim_space(v) |
	p := input.control.props[_]
	p.name == name
	v := split(p.value, ",")[_]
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