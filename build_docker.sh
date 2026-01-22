#!/bin/bash
NAMESPACE="${1:-codebase_b174_app}"
docker build -t "$NAMESPACE" .