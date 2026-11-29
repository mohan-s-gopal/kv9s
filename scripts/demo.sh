#!/bin/bash

# Quick feature tour for kv9s (prints text only, starts nothing)

echo "kv9s - a k9s-style terminal UI for Redis and Valkey"
echo "================================================================"
echo ""

echo "Views (press the number key):"
echo "  1  Keys     - browse and filter keys, inspect values, TTL and memory"
echo "  2  Info     - server info and stats"
echo "  3  Monitor  - live metrics, clients, command stats, slow log, cluster nodes"
echo "  4  CLI      - run Redis/Valkey commands with history"
echo "  5  Config   - view and save configuration"
echo "  6  Help     - keyboard shortcuts"
echo ""

echo "Quick start:"
echo "  ./kv9s                                   # localhost:6379"
echo "  ./kv9s -host redis.example.com -port 6380 -db 1"
echo "  ./kv9s -help                             # all options"
echo ""

echo "Keys view:"
echo "  /       focus the filter box (filters as you type)"
echo "  Tab     cycle focus"
echo "  Enter   view key details"
echo "  r       reload keys"
echo ""

echo "Monitor view:"
echo "  s       start/stop live monitoring"
echo "  d       cycle refresh rate"
echo "  c       clear screen"
echo ""

echo "Global:"
echo "  ESC     back to Keys view"
echo "  ?       help"
echo "  Ctrl+R  refresh current view"
echo "  Ctrl+C  quit"
echo ""

echo "Value display: string, list, set, hash, zset"
echo ""
echo "Start it with: ./kv9s"
