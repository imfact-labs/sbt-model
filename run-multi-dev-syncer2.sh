#!/bin/sh

#mongosh --quiet --eval "db.getSiblingDB('$1').dropDatabase()"
#if [ -n "$2" ]; then
#  mongosh --quiet --eval "db.getSiblingDB('$2').dropDatabase()"
#fi
#
#if [ -n "$3" ]; then
#  mongosh --quiet --eval "db.getSiblingDB('$3').dropDatabase()"
#fi
#
#if [ -n "$4" ]; then
#  mongosh --quiet --eval "db.getSiblingDB('$4').dropDatabase()"
#fi
#
#if [ -n "$5" ]; then
#  mongosh --quiet --eval "db.getSiblingDB('$5').dropDatabase()"
#fi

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

#rm -rf multi-data
#sleep 3
#go run main.go init --design=./yml/n0.yml ./yml/genesis.yml --log.level=$MITUMLOG
#sleep 3
nohup go run main.go run --design=./yml/n0.yml --dev.allow-consensus --log.level=$MITUMLOG --discovery=localhost:4321#tls_insecure > node0.out 2>&1 &
sleep 1
nohup go run main.go run --design=./yml/n1.yml --dev.allow-consensus --log.level=$MITUMLOG --discovery=localhost:4320#tls_insecure > node1.out 2>&1 &
sleep 1
nohup go run main.go run --design=./yml/n2.yml --dev.allow-consensus --log.level=$MITUMLOG --discovery=localhost:4320#tls_insecure > node2.out 2>&1 &
sleep 1
nohup go run main.go run --design=./yml/n3.yml --dev.allow-consensus --log.level=$MITUMLOG --discovery=localhost:4320#tls_insecure > node3.out 2>&1 &
sleep 1
go run main.go run --design=./yml/syncer.yml --dev.allow-consensus --log.level=$MITUMLOG --discovery=localhost:4320#tls_insecure