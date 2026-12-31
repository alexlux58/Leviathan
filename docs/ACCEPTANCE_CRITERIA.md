# Acceptance criteria

Local foundation is accepted when repeated fixture/config runs yield identical result hashes; future data cannot affect earlier signals; buys/sells preserve cash and fee invariants; limits fail closed; concurrent reservations cannot oversubscribe; stop/reset and live rejection are enforced server-side; API authentication and strict input validation work; idempotency survives restart; corrupted storage fails startup; race/fuzz tests and frontend type/build checks pass; dashboard uses actual returned results and clearly labels synthetic simulation.

Full M0–M10 completion is not implied by this foundation. Acceptance evidence for every remaining milestone must include code, test output, measured infrastructure/broker behavior, and recovery demonstrations. Cloud and broker screenshots/results must never be manufactured.
