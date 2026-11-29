package redis

import "strings"

// readOnlyCommands are commands that never modify data and are allowed in
// read-only mode. Anything not listed here is treated as a write.
var readOnlyCommands = setOf(
	"PING", "ECHO", "TIME", "INFO", "DBSIZE", "LASTSAVE", "ROLE", "RANDOMKEY",
	"EXISTS", "TYPE", "TTL", "PTTL", "EXPIRETIME", "PEXPIRETIME", "KEYS", "SCAN", "DUMP",
	"GET", "GETRANGE", "STRLEN", "MGET", "GETBIT", "BITCOUNT", "BITPOS",
	"HGET", "HGETALL", "HKEYS", "HVALS", "HLEN", "HMGET", "HEXISTS", "HSTRLEN", "HSCAN", "HRANDFIELD",
	"LRANGE", "LLEN", "LINDEX", "LPOS",
	"SMEMBERS", "SCARD", "SISMEMBER", "SMISMEMBER", "SRANDMEMBER", "SSCAN", "SINTER", "SUNION", "SDIFF",
	"ZRANGE", "ZREVRANGE", "ZRANGEBYSCORE", "ZREVRANGEBYSCORE", "ZRANGEBYLEX", "ZCARD", "ZCOUNT",
	"ZLEXCOUNT", "ZSCORE", "ZMSCORE", "ZRANK", "ZREVRANK", "ZSCAN", "ZRANDMEMBER",
	"XLEN", "XRANGE", "XREVRANGE", "PFCOUNT", "GEOPOS", "GEODIST", "GEOHASH",
)

// readOnlySubcommands lists the read-only subcommands of commands that also
// have write subcommands.
var readOnlySubcommands = map[string]map[string]bool{
	"CONFIG":  setOf("GET"),
	"CLIENT":  setOf("LIST", "INFO", "GETNAME", "ID"),
	"SLOWLOG": setOf("GET", "LEN"),
	"MEMORY":  setOf("USAGE", "STATS", "DOCTOR"),
	"CLUSTER": setOf("INFO", "NODES", "SLOTS", "SHARDS", "KEYSLOT", "MYID"),
	"OBJECT":  setOf("ENCODING", "FREQ", "IDLETIME", "REFCOUNT", "HELP"),
	"PUBSUB":  setOf("CHANNELS", "NUMSUB", "NUMPAT", "SHARDCHANNELS", "SHARDNUMSUB"),
	"XINFO":   setOf("STREAM", "GROUPS", "CONSUMERS", "HELP"),
	"COMMAND": setOf("COUNT", "INFO", "DOCS", "LIST", "GETKEYS"),
	"LATENCY": setOf("LATEST", "HISTORY", "DOCTOR", "GRAPH"),
	"ACL":     setOf("WHOAMI", "CAT"),
}

// IsReadOnlyCommand reports whether the command (and its first argument, for
// commands with subcommands) is known to be free of side effects.
func IsReadOnlyCommand(cmd string, args []string) bool {
	name := strings.ToUpper(strings.TrimSpace(cmd))
	if subs, ok := readOnlySubcommands[name]; ok {
		if len(args) == 0 {
			return false
		}
		return subs[strings.ToUpper(args[0])]
	}
	return readOnlyCommands[name]
}

func setOf(items ...string) map[string]bool {
	m := make(map[string]bool, len(items))
	for _, item := range items {
		m[item] = true
	}
	return m
}
