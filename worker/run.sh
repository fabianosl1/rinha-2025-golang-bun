#!/bin/sh
redis-server --daemonize yes --save "" --appendonly no --protected-mode no
./worker
