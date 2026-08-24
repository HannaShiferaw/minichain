#!/usr/bin/env bash

set -e

export PATH="${PWD}/bin:${PATH}"

function print_help() {
  echo "Usage: ./network.sh <up|down|clean>"
}

if [ "$1" = "up" ]; then
  echo "[1/3] Generating crypto material..."
  cryptogen generate --config=./crypto-config.yaml

  echo "[2/3] Generating channel artifacts..."
  mkdir -p channel-artifacts
  configtxgen -profile TwoOrgsOrdererGenesis -channelID system-channel -outputBlock ./channel-artifacts/genesis.block
  configtxgen -profile TwoOrgsChannel -channelID exportchannel -outputCreateChannelTx ./channel-artifacts/channel.tx
  configtxgen -profile TwoOrgsChannel -channelID exportchannel -outputAnchorPeersUpdate ./channel-artifacts/FarmerExporterMSPanchors.tx -asOrg FarmerExporterOrg
  configtxgen -profile TwoOrgsChannel -channelID exportchannel -outputAnchorPeersUpdate ./channel-artifacts/BankMSPanchors.tx -asOrg BankOrg

  echo "[3/3] Starting docker network..."
  docker compose up -d

  echo "Network started. Next: create the channel and install chaincode."

elif [ "$1" = "down" ]; then
  docker compose down -v

elif [ "$1" = "clean" ]; then
  docker compose down -v
  rm -rf organizations channel-artifacts

else
  print_help
  exit 1
fi
