package stock

import "github.com/redis/go-redis/v9"

// reserveScript:
// KEYS[1] = flash:stock:{sku}
// KEYS[2] = flash:hold:{order_id}
// ARGV[1] = qty
// ARGV[2] = ttl_seconds
// ARGV[3] = sku
// Return: 1 = reserved, 0 = insufficient stock, 2 = already reserved (idempotent)
var reserveScript = redis.NewScript(`
if redis.call("EXISTS", KEYS[2]) == 1 then
    return 2
end

local current = tonumber(redis.call("GET", KEYS[1]) or "0")
local qty = tonumber(ARGV[1])

if current >= qty then
    redis.call("DECRBY", KEYS[1], qty)
    redis.call("HSET", KEYS[2], "sku", ARGV[3], "qty", ARGV[1])
    redis.call("EXPIRE", KEYS[2], tonumber(ARGV[2]))
    return 1
end

return 0
`)

// releaseScript:
// KEYS[1] = flash:stock:{sku}
// KEYS[2] = flash:hold:{order_id}
// Return: 1 = released, 0 = hold not found (already released or expired)
var releaseScript = redis.NewScript(`
local qty = tonumber(redis.call("HGET", KEYS[2], "qty"))
if not qty then
    return 0
end

redis.call("INCRBY", KEYS[1], qty)
redis.call("DEL", KEYS[2])
return 1
`)
