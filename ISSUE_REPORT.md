# MediSlot Clinic — Round 2 Issue Report

Doctor directory, appointment slot booking, patient records, and clinic admin portal.

Total challenges: **21** across **6 segregated categories** (Frontend, Backend, Database / MongoDB, Authentication, Redis, Cloudinary).


## Frontend

| # | Issue | Severity | Reproduction & Expected Fix |
|---|---|---|---|
| 01 | Missing doctor avatar fallback | Low | View `/doctors` for a doctor without `avatarUrl`; the card shows a broken image instead of a clean initials/avatar fallback. |
| 02 | Slot picker allows selecting past appointment times | Low | Open booking for today; elapsed slots remain enabled and clickable. |
| 03 | Switching doctors shows previous doctor's slots on slow response | High | Click Doctor A (slow network) then immediately Doctor B. Doctor A's slots overwrite Doctor B's view when they arrive last. |
| 04 | Back to Doctors breadcrumb navigates to `/` | Low | Open a doctor detail page directly and click **Back to Doctors**; it routes to `/` instead of `/doctors`. |

## Backend

| # | Issue | Severity | Reproduction & Expected Fix |
|---|---|---|---|
| 05 | Double-booking same doctor and time slot allowed | High | Send two `POST /api/appointments` requests for the same `doctorId` and `slot`. Missing uniqueness/conflict check creates both. |
| 06 | Cancelling an already completed appointment succeeds | Moderate | Call `PUT /api/appointments/:id/cancel` on a `completed` visit; backend updates status to `cancelled`. |
| 07 | Consultation fee discount uses integer truncation | Low | Apply a percentage discount to a consultation fee; integer division drops fractional values inconsistently. |
| 08 | Missing ownership check on `GET /api/appointments/:id` | High | Authenticate as Patient B and fetch Patient A's appointment ID; backend returns Patient A's record instead of `403`. |

## Database / MongoDB

| # | Issue | Severity | Reproduction & Expected Fix |
|---|---|---|---|
| 09 | Specialty filter scans all doctors and filters in Go | Moderate | Call `GET /api/doctors?specialty=Cardiology`. MongoDB `Find` queries `{}` instead of filtering by `specialty` in BSON. |
| 10 | Cancelled appointments still block slot availability | Moderate | Cancel an appointment and re-query available slots; MongoDB query omits `status: {$ne: "cancelled"}`. |
| 11 | Appointment date stored as raw string instead of `time.Time` | Moderate | Save or update `appointmentDate`; it stores a string instead of a BSON Date, breaking date-range queries. |

## Authentication

| # | Issue | Severity | Reproduction & Expected Fix |
|---|---|---|---|
| 12 | Signup accepts weak 3-character passwords | Low | Register a patient with password `123`; no strong-password validation rejects it. |
| 13 | Doctor/Patient sees Admin Clinic Settings controls | Moderate | Log in as `patient` and open `/admin`. Admin-only schedule/doctor creation controls render and fail with `403`. |
| 14 | Expired JWT is not cleared on `401` response | Low | Use an expired token; `api.js` leaves `token` in `localStorage` instead of clearing it and redirecting to `/login`. |

## Redis

| # | Issue | Severity | Reproduction & Expected Fix |
|---|---|---|---|
| 15 | Slot lock key omits `date` parameter | High | Lock `10:00` on `2026-12-25`; Redis key `slot:lock:{doctorId}:{slot}` blocks `10:00` on all future dates. |
| 16 | App panics when Redis is disabled (`REDIS_DISABLED=true`) | Low | Disable Redis and call `GET /api/doctors`. `GetCachedDoctors` calls `RedisClient.Get` without `IsRedisAvailable()`. |
| 17 | Doctor cache not invalidated after schedule update | Moderate | Update a doctor's fee or availability in Admin; public directory serves stale cached data. |
| 18 | Top-rated doctors `ZRemRangeByRank` trims highest-rated doctors | High | Record >100 ratings; `ZRemRangeByRank(ctx, key, 100, -1)` evicts top-rated doctors instead of `(0, -101)`. |

## Cloudinary

| # | Issue | Severity | Reproduction & Expected Fix |
|---|---|---|---|
| 19 | Wrong multipart field name breaks prescription/avatar upload | Low | `uploadImage` sends `file` while `UploadImage` expects `image`, returning `400 No file uploaded`. |
| 20 | Non-image `.exe`/`.txt` file accepted by upload endpoint | Moderate | Upload a `.txt` file to `/api/upload`; missing MIME validation passes it straight to Cloudinary. |
| 21 | Failed prescription upload wipes appointment notes | Moderate | Trigger a `500` on upload; the `catch` handler resets the entire form state. |
