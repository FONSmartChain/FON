## Temporary Maintenance Mode for Validators

Temporary Maintenance is designed to last from one to a few hours. The validator seat is temporarily removed from the block-producing rotation during maintenance. Because extended offline maintenance is discouraged, the validator will still be slashed if maintenance exceeds the configured threshold. Validators that become unresponsive without claiming scheduled maintenance will also be placed into Temporary Maintenance mode automatically.

- **enterMaintenance**: A validator can claim scheduled maintenance by sending a transaction signed by its consensus key.
- **exitMaintenance**: The validator can exit maintenance and rejoin block production by sending an exit transaction.

See the [FON Smart Chain Documentation](https://docs.fonscan.io) for further details.

## How to Enter / Exit Maintenance

### Running `geth`
Ensure that the consensus address of your validator is unlocked on your node.

### Attach to the Interactive Console
```shell
$ geth attach geth.ipc
```

### Enter Maintenance
```javascript
web3.eth.sendTransaction({
   from: "consensus address of your validator",
   to: "0x0000000000000000000000000000000000001000",
   data: "0x9369d7de"
})
```

### Exit Maintenance
```javascript
web3.eth.sendTransaction({
   from: "consensus address of your validator",
   to: "0x0000000000000000000000000000000000001000",
   data: "0x04c4fec6"
})
```
