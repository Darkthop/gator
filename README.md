                ┌─────────────────────────┐
                │     User CLI Input      │
                └────────────┬────────────┘
                             │
                             ▼
                ┌─────────────────────────┐
                │  Command Routing Engine │
                └────────────┬────────────┘
                             │
                             ▼
                ┌─────────────────────────┐
                │    Application State    │
                │   (Config & DB Layer)   │
                └────────────┬────────────┘
                             │
     ┌───────────────────────┴───────────────────────┐
     ▼                                               ▼
│ Network Operations│                           │ Database Layer    │
│ (fetchFeed Context│                           │ (PostgreSQL Engine│
│  & XML Decoder)   │                           │   via sqlc driver)│


---

## 🛠️ Prerequisites & Local Topology

To deploy or compile this pipeline locally, verify your system matches the engineering checklist beneath:

* **Go Compiler:** Version `1.21` or later.
* **Database Management:** PostgreSQL instance running natively or containerized.
* **Migration Framework:** Press `goose` to manage database version control schemas.
* **Code Generation:** Make sure `sqlc` is installed to compile raw SQL queries into standard Go methods.

---

## 🚀 Installation & Build Pipelines

1.  **Clone the Architecture:**
    ```bash
    git clone [https://github.com/Darkthop/Gator.git](https://github.com/Darkthop/Gator.git)
    cd Gator
    ```

2.  **Initialize Schema Blueprints:**
    Point your Goose driver to your local database instance and run your up-migrations to generate the tables (`users`, `feeds`, `feed_follows`, `posts`):
    ```bash
    goose postgres "postgres://your_user:your_pass@localhost:5432/gator_db" up
    ```

3.  **Compile Go Executable Matrix:**
    ```bash
    go build -o gator .
    ```

---

## 📖 Command Matrix & Operational Manual

Interact with your executable by passing specific command parameters natively via the terminal interface:

### 👤 Identity Management

#### Account Creation
Registers a unique account into the user table mesh.
```bash
./gator register <username>

User Sign-In Context
Updates the local config profile layer state context to point to a targeted user string.

Bash


./gator login <username>
Directory Enumeration
Lists all registered database users, identifying which account holds the active local context lock.

Bash


./gator users