# pokedex-go

A minimalist, CLI-based Pokedex built as a hands-on project to learn Go.

## Available Commands

| Command | Usage | Description |
| :--- | :--- | :--- |
| `help` | `help` | Display all available commands |
| `search` | `search <name/id>` | Search for a Pokémon by its name or ID |
| `evolution` | `evolution <id>` | View the evolution chain of a specific Pokémon |
| `exit` | `exit` | Close the Pokedex application |

## Getting Started

### Prerequisites
Make sure you have [Go](https://go.dev/doc/install) installed on your machine.

### Installation & Running

1. Clone the repository:
```bash
git clone https://github.com/manishdait/pokedex-go.git
cd pokedex-go
```

2. Build Project:
```bash
go build
```

3. Run Project:
```bash
./pokedex-go
```

4. Run Unit Tests
```bash
go test ./...
```