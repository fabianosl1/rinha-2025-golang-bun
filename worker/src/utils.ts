import { redis } from "bun"; 

export async function setupDatabase() {
    await ensureSuccess(() => redis.send('XGROUP', ['CREATE', 'payment:stream', 'payment:workers', '$', 'MKSTREAM']))    
    await ensureSuccess(() => redis.send('TS.CREATE', ['payment:default:amount', 'DUPLICATE_POLICY', 'SUM']))
    await ensureSuccess(() => redis.send('TS.CREATE', ['payment:default:count', 'DUPLICATE_POLICY', 'SUM']))    
    await ensureSuccess(() => redis.send('TS.CREATE', ['payment:fallback:amount', 'DUPLICATE_POLICY', 'SUM']))
    await ensureSuccess(() => redis.send('TS.CREATE', ['payment:fallback:count', 'DUPLICATE_POLICY', 'SUM']))
}

export async function ackMessage(id: string) {
    await Promise.all([
        redis.send('XACK', ['payment:stream', 'payment:workers', id]),
        redis.send('XDEL', ['payment:stream', id])
    ])
}

async function ensureSuccess(call: () => Promise<unknown>) {
    try {
        return await call()
    } catch (err) { }
}