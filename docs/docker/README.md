## Docker Deployment

Included in this repository is a `Dockerfile` for building and launching a FON Smart Chain (`FSC`) full node.

### Build the Image

```bash
make docker
```

If your host uses Apple Silicon (`arm64`) and you want to target `linux/amd64`, pass `--platform`:

```bash
docker build --platform linux/amd64 -t fonsmartchain/fsc:latest -f Dockerfile .
```

### Run the Container

Put a `config.toml` (for example one produced with `geth dumpconfig`) and the genesis file of your network under `./config`, and mount `./config` to `/fsc/config` inside the container:

```bash
docker run -v $(pwd)/config:/fsc/config --rm --name fsc -it fonsmartchain/fsc:latest
```

You can also pass extra `geth` flags to override configuration values:

```bash
docker run -v $(pwd)/config:/fsc/config --rm --name fsc -it fonsmartchain/fsc:latest \
  --http.addr 0.0.0.0 --http.port 8545 --http.vhosts '*' --verbosity 3
```

To open a shell inside the running container:

```bash
docker exec -it fsc /bin/bash
```

### Kubernetes Example

```yaml
containers:
  - name: fsc
    image: fonsmartchain/fsc:latest
    ports:
      - name: p2p
        containerPort: 20103
      - name: rpc
        containerPort: 8545
      - name: ws
        containerPort: 8546
    volumeMounts:
      - name: fsc-config
        mountPath: /fsc/config
volumes:
  - name: fsc-config
    configMap:
      name: cm-fsc-config
```

ConfigMap template:

```yaml
apiVersion: v1
kind: ConfigMap
metadata:
  name: cm-fsc-config
data:
  config.toml: |
    ...
  genesis.json: |
    ...
```
