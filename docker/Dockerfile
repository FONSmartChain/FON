FROM golang:1.16-alpine as fsc

RUN apk add --no-cache make gcc musl-dev linux-headers git bash

ADD . /fsc
WORKDIR /fsc
RUN make geth
RUN mv /fsc/build/bin/geth /usr/local/bin/geth

EXPOSE 8545 8547 30303 30303/udp
ENTRYPOINT [ "/usr/local/bin/geth" ]

FROM ethereum/solc:0.6.4-alpine as fsc-genesis

RUN apk add --d --no-cache ca-certificates npm nodejs bash alpine-sdk

RUN git clone https://github.com/FONSmartChain/fsc-genesis-contract-fsc.git /root/genesis \
    && rm /root/genesis/package-lock.json && cd /root/genesis && npm install

COPY docker/init_holders.template /root/genesis/init_holders.template

COPY --from=fsc /usr/local/bin/geth /usr/local/bin/geth

ENTRYPOINT [ "/bin/bash" ]
