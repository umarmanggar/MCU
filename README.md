# Medical Check Up (MCU) Application

A terminal application for managing a hospital's Medical Check Up service, written in Go **without any framework**. The standard library does everything except masked password input, which uses the official `golang.org/x/term` package (the only external dependency). It covers patient registration, examination scheduling and result recording, with a role-based menu so every staff member only sees what their job requires.

The project focuses on core algorithms: CRUD, sequential and binary search, selection and insertion sort, all implemented by hand on fixed-size arrays.

> The user interface and the identifiers in the source code are in Indonesian.

## Features

- **Role-based access** for four roles: Admin, Petugas (front desk), Penunjang (lab and radiology) and Dokter (doctor).
- **CRUD** for patients, MCU packages, examination results and user accounts.
- **Search**
  - Sequential search by name, status, result type and account.
  - Binary search by ID (the data is sorted by ID first).
- **Sort** (ascending or descending)
  - Selection sort by name.
  - Insertion sort by date, cost and ID.
- **Visit status tracking** with enforced transitions and a separate follow-up decision.
- **Account approval:** self-registered accounts stay inactive until an Admin assigns a role.
- **Masked password input:** every typed character shows as `*` (Backspace works), and new passwords must be typed twice.
- **Sample data** so every role can be tried right away.

## Roles and permissions

| Capability | Admin | Petugas | Penunjang | Dokter |
|---|:---:|:---:|:---:|:---:|
| View patients, packages and results | yes | yes | yes | yes |
| Register, edit, delete and cancel patients | | yes | | |
| Manage MCU packages | yes | | | |
| Enter, edit and delete examination results | | | yes | |
| Start and finish examinations | | | yes | |
| Write conclusion and follow-up | | | | yes |
| Manage accounts, summary report | yes | | | |

All rules live in one place: [`internal/akses`](internal/akses/akses.go). Menus only offer what the logged-in role is allowed to do.

## Patient visit status

```
Terdaftar -> Dalam Pemeriksaan -> Menunggu Dokter -> Selesai
    \                \
     +----------------+--> Dibatalkan
```

| Status | Meaning | Moved by |
|---|---|---|
| Terdaftar | Registered, waiting to be examined | Petugas (registration) |
| Dalam Pemeriksaan | Examination in progress | Penunjang (or automatically on the first result) |
| Menunggu Dokter | All results in, waiting for the doctor | Penunjang |
| Selesai | Doctor has written the conclusion | Dokter |
| Dibatalkan | Visit cancelled | Petugas |

The **follow-up** (pulang, kontrol ulang, rujuk poli spesialis, rujuk rawat inap) is recorded separately by the doctor when the visit is finished. Results and patient data are locked once a visit is finished or cancelled.

## Getting started

Requirements: Go (see the `go` line in [`go.mod`](go.mod)).

```bash
git clone https://github.com/umarmanggar/MCU.git
cd MCU
go run ./cmd/mcu
```

The first run downloads `golang.org/x/term`, so an internet connection is needed once.

Other commands:

```bash
go build -o bin/mcu ./cmd/mcu   # build a binary
go test ./...                   # run unit tests
go vet ./...                    # static checks
```

### Demo accounts

| Role | UserID | Password |
|---|---|---|
| Admin | `admin` | `admin123` |
| Petugas | `petugas` | `petugas123` |
| Penunjang | `penunjang` | `penunjang123` |
| Dokter | `dokter` | `dokter123` |

The sample data (accounts, three packages, four patients at different stages) is loaded in `cmd/mcu/main.go`. Remove the `contoh.Isi(rs)` call to start with empty data.

### Input conventions

- Every answer is read as a whole line, so names may contain spaces.
- Invalid numbers are asked for again instead of crashing the program.
- Dates are typed as `yyyy mm dd`, for example `2026 12 23`.
- A password is limited to 3 attempts per sign-in. Password input is masked only in a real terminal; when input is piped from a file it is read as a normal line.

## Project structure

```
cmd/mcu/            entry point (main.go)
internal/
  model/            data types, constants, status rules, lookup helpers
  akses/            roles and permission rules
  tampilan/         terminal output, line-based input, generic menu
  akun/             sign up, sign in, account management
  paket/            MCU packages: CRUD, search, sort
  pasien/           patients: CRUD, search, sort, visit status flow
  hasil/            examination results (lab and radiology)
  menu/             application flow and role-based main menu
  contoh/           sample data
```

Dependencies only point downwards, so there are no import cycles:

```
cmd/mcu -> menu -> {akun, pasien, paket, hasil} -> {tampilan, akses, model}
pasien  -> paket, hasil
```

All state is held in a single `model.Data` value that is passed by pointer. Records live in fixed-size arrays of 256 entries. Deleting a record only clears its `Ada` flag, and the slot is reused by the next insert.

## Design decisions

- **IDs are generated automatically**, so duplicate IDs cannot happen.
- **A package price is copied to the patient at registration.** Later price changes do not alter existing bills; renaming a package does update the name on existing patients.
- **A package that patients still use cannot be deleted.** Deleting a patient also deletes their results.
- **Sort and binary search work in place:** searching by ID sorts the array by ID first.
- Medication, inpatient rooms, insurance claims (e.g. BPJS) and specialist scheduling are outside the scope of an outpatient MCU flow.

## Diagrams

The design diagrams are drawn in [draw.io](https://app.diagrams.net/#G19n5uSxm1xXmEafY8LuxPX0VBFRlIRUE-) (`MCU.drawio`, one diagram per page):

- **Flowcharts:** overall application flow, login, binary search, selection sort, insertion sort, add data and status change.
- **UML:** use case, state (patient status), class (data structures) and sequence (one visit from registration to conclusion).
- **Structure:** package architecture and the menu hierarchy per role.

## Limitations and ideas

- Data lives in memory only and is lost when the program exits. Saving to a file (JSON or CSV) is the natural next step.
- Passwords are stored as plain text, which is fine for a coursework demo but must be hashed in any real system.
- The array capacity is fixed at 256 records per type.

## Authors

Keisha Hernantya Zahra and Muhammad Umar, class DS-47-03.
