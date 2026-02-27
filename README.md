1. Product in one sentence

EcoLoop Moldova implementation layer + traceability system\*\* that routes surplus edible food to donation/discount and routes inedible organic leftovers to compost / feed / biogas, starting with a pilot neighborhood in Chișinău.

2. The “why now” (problem framing)

Businesses and households generate organic waste and surplus food, but lack an easy, compliant workflow to: (a) donate safely, (b) separate organics, (c) prove impact, (d) connect to processors/farmers.

Municipalities need lower landfill costs, and agriculture needs cheaper inputs (compost/fertilizer/feed).

3. Who the product is for (personas)

Food Donor (Restaurant / Supermarket / Market vendor)
Goal: dispose less, avoid risk, reduce costs, improve brand.

Receiver (NGO / food bank / social canteen)
Goal: get predictable donations fast, with safe handling notes.

Collector / Operator (waste/logistics partner or EcoLoop ops)
Goal: optimize pickups, prove chain of custody.

Processor (compost hub / biogas / feed processor)
Goal: stable organic input streams, traceability by batch.

Farmer / Buyer of outputs
Goal: acquire compost/fertilizer/feed at good price, with quality info.

Municipality / program sponsor
Goal: measurable diversion from landfill + reporting.

4. Value proposition (what each gets)

Donors: one-click “donate or divert”, legal-ish paperwork templates, impact dashboard.

NGOs: real-time offers, pickup scheduling, basic safety/traceability.

Operators/processors: batch tracking, routing, demand forecast.

Municipality: KPI reporting (kg diverted, CO₂ estimates, participation rates).

5. Product scope (what it is / what it isn’t)

Is:

A workflow + marketplace + reporting platform for surplus food and organics.

A traceability system (lots/batches) for compliance and trust.

6. Core user journeys (MVP flows)
   Flow A — “Edible surplus → Donation”

Donor creates an Offer: item type, quantity, expiry/time window, pickup address.

NGOs near-by get notified; one reserves the offer.

Pickup happens; NGO confirms receipt (timestamp + optional photo).

System generates a simple handover record (for audit + donor confidence).

Flow B — “Inedible organics → Compost/Processor”

Donor logs Organic Batch (veg scraps / mixed organics / bakery waste).

Operator assigns pickup route (manual in MVP; optimization later).

Processor confirms receipt and creates Processing Lot.

Outputs (compost) become available listings for farmers.

Flow C — “Impact Reporting”

Dashboard by org + by area: kg donated, kg diverted, estimated landfill avoided, estimated CO₂.

7. MVP feature list
   Must-have (ship this)

Auth + roles (Donor / NGO / Operator / Processor / Admin)

Create & claim donation offers

Create organic batches + confirm receipt

Basic map list (nearby offers / batches) or simple distance filter

Impact dashboard (simple KPIs)

Exportable handover record (PDF optional; even HTML download ok)

Nice-to-have (if time)

“Near-expiry nudges” for retailers (your “Temaedori Moldova” concept)

“Zero Risipă” badge for participating businesses

Basic route planning for operator (even manual drag-drop order)

Later

Automated route optimization

Integrations (POS, inventory)

Quality certification workflows for compost/feed

8. Data model (minimum entities)

User (role, org_id)

Organization (type: donor/ngo/operator/processor/farmer/municipality)

Offer (edible surplus) → status: posted/reserved/collected/cancelled

Batch (organic) → status: logged/picked_up/received/processed

HandoverRecord (offer_id, signatures/confirmations, timestamps, notes)

ProcessingLot (input batches → output product)

ProductListing (compost/feed availability, qty, price/free, pickup/delivery)

9. Compliance & legal design-by-default (practical for Moldova)

This is where your 3 jurists can make the product credible:

MVP compliance posture:

Add classification at creation time:

Edible donation vs Inedible organics

Add basic safety fields for edible donations:

time window, storage condition checkbox, allergens note (if applicable)

Add chain-of-custody confirmations:

donor posted → NGO reserved → NGO received

Add terms / disclaimers + standardized “handover record” to reduce perceived risk.

This doesn’t replace regulation, but it shows “implementation readiness” and reduces friction for donors.

10. Non-functional requirements (keep it simple but clear)

Fast onboarding: <2 minutes to post first offer/batch

Auditability: immutable timestamps for status changes

Privacy: minimum personal data; org-level reporting

Offline-tolerant: PWA-friendly (optional)

11. Definition of success (KPIs for jury + pilot)
    participating donors / NGOs

kg edible food donated

kg organics diverted

estimated CO₂ avoided (simple factor-based estimate)

average time-to-claim donation

% offers successfully collected

## DEV STACK

Backend: Go + Sponge

Go version is go1.25.0.

Sponge framework (go-dev-frame/sponge) is a Go dev framework centered on code generation (“Definition is Code”) and integrates Gin + gRPC, scaffolding, etc.

Frontend: Angular (latest) + daisyUI

Current Angular releases are in the v21 line.

daisyUI can be used with Angular. It’s a Tailwind plugin, so you’ll be using Tailwind utilities + daisyUI component classes inside Angular templates.

Database: Postgres (latest)

Latest major is PostgreSQL 18.
