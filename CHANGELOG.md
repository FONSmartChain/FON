# Changelog

## v1.2.0

Source release of the FON Smart Chain (`FSC`) client (chain ID `201022`).

- Consensus engine package is `consensus/apos`; the chain configuration key and the RPC namespace are `apos`.
- Fork blocks in the chain configuration are named `altairBlock`, `vegaBlock`, `rigelBlock`, `denebBlock`, `siriusBlock`, `antaresBlock`, `polarisBlock` and `capellaBlock`. FSC Mainnet activates Altair and Vega at genesis.
- Fixed an intermittent `invalid merkle root` error during block import. After a block had been validated, the commit step could pick up the account trie that the prefetcher had loaded for the parent state and report the parent state root instead of the block's. The prefetcher is now detached from the state once it has been stopped. Consensus rules are not affected.
- `genesis.json` is a sample genesis file rendered from the sources in [`fsc-genesis-contract-fsc`](https://github.com/FONSmartChain/fsc-genesis-contract-fsc), with placeholder accounts (genesis hash `0x95e192cfb52e0e372ce31f97055a77177cc2d40ad2ea10e727b1c33ad2d1563d`). It is not the genesis file of FSC Mainnet.
