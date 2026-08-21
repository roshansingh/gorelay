# plan

| Day    | Build                                    | Go concept                       |
| ------ | ---------------------------------------- | -------------------------------- |
| **1**  | Repo, README, `/health` HTTP API         | modules, packages, `net/http`    |
| **2**  | `POST /events` accepting JSON            | structs, JSON, methods           |
| **3**  | Model endpoints + deliveries             | package organization, pointers   |
| **4**  | Repository abstraction + in-memory store | interfaces                       |
| **5**  | Async delivery worker                    | goroutines + channels            |
| **6**  | Configurable worker pool                 | concurrency                      |
| **7**  | Real HTTP webhook delivery               | `http.Client`, errors, context   |
| **8**  | Retries + exponential backoff            | timers, `select`, context        |
| **9**  | PostgreSQL persistence                   | `pgx`, DB lifecycle              |
| **10** | Idempotency                              | constraints, error wrapping      |
| **11** | HMAC webhook signing                     | crypto, byte slices              |
| **12** | Per-endpoint concurrency/rate limits     | channels, mutexes, ticker        |
| **13** | Tests + race detector                    | table tests, `httptest`, `-race` |
| **14** | Docker + README + demo                   | graceful shutdown, polish        |

