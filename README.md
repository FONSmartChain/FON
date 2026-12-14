# FON Smart Chain (FSC) Go Client

[![License: LGPL v3](https://img.shields.io/badge/License-LGPL%20v3-blue.svg)](https://www.gnu.org/licenses/lgpl-3.0)
[![Chain ID](https://img.shields.io/badge/Chain%20ID-201022-2ea44f.svg)](https://fonscan.io)

Go implementation of the **FON Smart Chain (FSC)** protocol: an EVM-compatible chain secured by the **`APoS`** (Proof of Staked Authority) consensus engine.

- **Website**: [https://fonchain.io](https://fonchain.io)
- **Block Explorer**: [https://fonscan.io](https://fonscan.io)
- **Documentation**: [https://docs.fonscan.io](https://docs.fonscan.io)

FON Smart Chain started its development from a fork of go-ethereum, so many tools, binaries and documents keep their Ethereum names, such as `geth`.

---

## Network Parameters

| Parameter | Value |
| :--- | :--- |
| **Network Name** | FON Smart Chain Mainnet |
| **Native Currency** | `FON` (18 decimals) |
| **Chain ID / Network ID** | `201022` (`0x3113e`) |
| **Consensus** | `APoS` (`consensus/apos`) |
| **Block Interval** | 3 seconds |
| **Epoch Length** | 200 blocks |
| **Genesis Hash** | `0x6805a75c175abf42bfcb5dc7ddfe0e5ef0cf394ef9a25dd0ab4cb4fc3e21c24e` |
| **Public RPC** | `https://fsc-dataseed1.fonscan.io` … `https://fsc-dataseed4.fonscan.io` |
| **P2P Peers** | see `static-nodes.json` (the public nodes listen on port `20103` or `30303`) |

The `genesis.json` in this repository is a sample, see [Running a Node](#running-a-node).

---

## How the Chain Works

### Block production

Validators take turns sealing blocks every 3 seconds. The validator whose turn it is produces the block with difficulty 2; the others may step in with difficulty 1 if it is late. A validator may sign at most one block out of every `N/2 + 1` consecutive blocks, where `N` is the size of the validator set.

The engine reads the active validator set from the `FSCValidatorSet` system contract at every epoch block (every 200 blocks) and stores it in the block header.

### Becoming a validator

Validator election is handled on chain by two genesis contracts (sources in [`fsc-genesis-contract-fsc`](https://github.com/FONSmartChain/fsc-genesis-contract-fsc)):

1. **Register a node** — call `reg(name, url)` on the `Vote` contract (`0x0000000000000000000000000000000000001009`) with exactly **9999 FON**. The deposit is returned in full by `unreg()`.
2. **Vote with stake** — anyone can call `deposit(nodeId)` with FON to vote for a registered node, and `withdraw(nodeId, amount)` to take the stake back at any time. Nodes with a non-zero stake are kept in an on-chain ranking sorted by total stake (at most 100 ranked nodes).
3. **Election** — `activeNode()` returns the **top 20** ranked nodes. `refreshValidators()` on `FSCValidatorSet` (`0x0000000000000000000000000000000000001000`) can be called by anyone, takes effect at most once every **3600 blocks** (about 3 hours), and replaces the validator set with the genesis node plus those top 20 nodes — **21 validators at most**.

A validator's consensus address, fee address and node owner address are the same account: the one that called `reg`.

### Fees and rewards

- Gas fees of a block are collected by the block producer and forwarded by system transactions at the end of the block.
- While the `SystemReward` contract (`0x…1002`) holds less than 100 FON, 1/16 of the block fees goes to it.
- The rest is deposited into `FSCValidatorSet`. A share defined by `devRate` (15% at genesis, changeable by the development account up to 30%) is reserved for the development account, and the remainder is credited to the validator that produced the block.
- Credited rewards are paid out to the validators' fee addresses each time the validator set is refreshed.

The `Vote` contract does not distribute rewards to voters; any sharing between a node and its voters happens outside of the system contracts.

### Slashing and maintenance

- `SlashIndicator` (`0x…1001`) counts the blocks each validator fails to produce in its turn. At 50 and 100 missed blocks the validator's pending reward is shared out among the other validators (misdemeanor). At 150 the pending reward is shared out again, the validator is removed from the active set until the next refresh, and its counter starts over (felony).
- A validator can call `enterMaintenance()` / `exitMaintenance()` on `FSCValidatorSet` to step out of rotation temporarily, see [`docs/apos/validator-maintenance.md`](docs/apos/validator-maintenance.md).

### System contracts

| Address | Contract | Role |
| :--- | :--- | :--- |
| `0x…1000` | `FSCValidatorSet` | Validator set, reward accounting, maintenance mode |
| `0x…1001` | `SlashIndicator` | Missed-block accounting and slashing |
| `0x…1002` | `SystemReward` | System reward pool |
| `0x…1003` – `0x…1008` | — | Addresses of cross-chain modules, which are not in use. The sample `genesis.json` leaves them without code |
| `0x…1009` | `Vote` | Node registration and stake voting |
| `0x…1010` | `Multicall` | Batched read-only calls |
| `0x…2000` | `CrossChain` | Package sequencing; called by `SlashIndicator` when a validator is removed for a felony |

The bytecode of these contracts is part of the genesis block and cannot be changed without a network upgrade.

---

## Building from Source

Building `geth` requires Go and a C compiler. The Docker image in this repository builds with Go 1.17; this tree was last built and tested with Go 1.19.

A prebuilt Linux (amd64) binary is attached to each [release](https://github.com/FONSmartChain/FON/releases), together with its SHA-256 checksum.

```shell
git clone https://github.com/FONSmartChain/FON.git
cd FON
make geth
```

To build the full suite of utilities:

```shell
make all
```

Binaries are placed under `./build/bin/`.

## Executables

| Command | Description |
| :---: | :--- |
| **`geth`** | Main FON Smart Chain client. Runs as a full node (default) or archive node, and exposes JSON-RPC over HTTP, WebSocket and IPC. |
| `clef` | Stand-alone signing tool, usable as a backend signer for `geth`. |
| `devp2p` | Utilities to interact with nodes on the networking layer. |
| `abigen` | Generates type-safe Go bindings from contract ABIs or Solidity sources. |
| `bootnode` | Lightweight node that only takes part in peer discovery. |
| `evm` | Runs EVM bytecode in a configurable environment for debugging. |
| `rlpdump` | Converts binary RLP dumps into a readable hierarchical form. |
| `faucet` | Faucet for test networks, supporting `FON` and `FRC20` tokens. |

---

## Running a Node

### The sample genesis file

`genesis.json` is a sample genesis file. It is the file rendered by [`fsc-genesis-contract-fsc`](https://github.com/FONSmartChain/fsc-genesis-contract-fsc) from the contract sources published there, and the accounts it names — the genesis validator, the development account and the initial holder — are placeholders for which no private key is known.

- It is **not** the genesis file of FSC Mainnet. Its genesis hash is `0x95e192cfb52e0e372ce31f97055a77177cc2d40ad2ea10e727b1c33ad2d1563d`, not the mainnet genesis hash listed above, so a node initialised with it does not synchronise with FSC Mainnet. The mainnet genesis file is not part of this repository.
- A network started from it as it is does not produce blocks, because nobody can sign for the placeholder validator.

### Starting a network of your own

1. Render a genesis file that names accounts you control, following the README of [`fsc-genesis-contract-fsc`](https://github.com/FONSmartChain/fsc-genesis-contract-fsc).

2. Initialise the data directory of every node with that file:

```shell
./build/bin/geth --datadir ./node init ./genesis.json
```

3. Start a node:

```shell
./build/bin/geth \
  --datadir ./node \
  --networkid 201022 \
  --port 20103 \
  --http --http.addr 127.0.0.1 --http.port 8545 \
  --http.api eth,net,web3,txpool
```

   A validator additionally needs its account in the keystore of the data directory and the flags `--mine --miner.etherbase <address> --unlock <address> --password <file>`.

A TOML configuration file can be used instead of flags:

```shell
./build/bin/geth dumpconfig > config.toml
./build/bin/geth --config ./config.toml --datadir ./node
```

### RPC namespaces

Besides the standard `eth`, `net`, `web3`, `txpool`, `debug`, `admin` and `personal` namespaces, the consensus engine exposes the `apos` namespace (`apos_getSnapshot`, `apos_getSnapshotAtHash`, `apos_getValidators`, `apos_getValidatorsAtHash`).

> **Security notice**: do not expose the HTTP or WebSocket endpoints to the public internet with the `personal`, `admin` or `miner` namespaces enabled or with unlocked accounts.

---

## License

The library (all code outside of the `cmd` directory) is licensed under the [GNU Lesser General Public License v3.0](https://www.gnu.org/licenses/lgpl-3.0.en.html), included in `COPYING.LESSER`.

The binaries (all code inside of the `cmd` directory) are licensed under the [GNU General Public License v3.0](https://www.gnu.org/licenses/gpl-3.0.en.html), included in `COPYING`.
