#!/bin/bash
set -e

FSC_CONFIG=${FSC_HOME}/config/config.toml
FSC_GENESIS=${FSC_HOME}/config/genesis.json

# Init genesis state if geth data dir does not exist
DATA_DIR=$(cat ${FSC_CONFIG} | grep -A1 '\[Node\]' | grep -oP '\"\K.*?(?=\")')

GETH_DIR=${DATA_DIR}/geth
if [ ! -d "$GETH_DIR" ]; then
  geth --datadir ${DATA_DIR} init ${FSC_GENESIS}
fi

exec "geth" "--config" ${FSC_CONFIG} "$@"
