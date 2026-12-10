#!/bin/sh

mongosh --quiet --eval "db.getSiblingDB('$1').dropDatabase()"

MITUMLOG=debug
for arg in "$@"; do
  case $arg in
    --loglevel=*)
    MITUMLOG="${arg#*=}"
    shift
    ;;
    *)
    shift
    ;;
  esac
done

echo "rm -rf mitum-data"
rm -rf mitum-data

sleep 2
echo "go run main.go init --design=./standalone.yml genesis-design.yml"
go run main.go init --design=./standalone.yml genesis-design.yml

echo "go run main.go run --design=./standalone.yml --dev.allow-consensus --log.level=$MITUMLOG"
sleep 2
go run main.go run --design=./standalone.yml --dev.allow-consensus --log.level=$MITUMLOG