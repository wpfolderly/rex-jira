#!/usr/bin/env bash
set -e
exec "$(dirname "$0")/../dist/rex-jira" --sidebar
