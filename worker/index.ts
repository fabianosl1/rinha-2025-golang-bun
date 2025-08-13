import { redis } from "bun";
import { defaultService, makePostPayment, type Payment } from "./src/payment-service";
import { ConcurrencySemaphore } from "./src/semaphore";
import { ackMessage, setupDatabase } from "./src/utils";

const semaphore = new ConcurrencySemaphore(128)

init()

async function init() {
  await setupDatabase()

  while (true) {
    try {
      await loop()
    } catch (err) {
      console.log(err)
    }
  }
}

async function loop() {
  const size = semaphore.capacity()

  if (size === 0) return;

  const stream = await redis.send('XREADGROUP', ['GROUP', 'payment:workers', "payment:worker", 'COUNT', size.toString(), 'BLOCK', '100', 'STREAMS', 'payment:stream', '>'])

  if (stream === null) return;

  await Promise.all(
    stream["payment:stream"].map(([messageId, [_, paymentStr]]: any) => processPayment(paymentStr, messageId))
  )
}

async function processPayment(paymentStr: string, messageId: string) {
  ackMessage(messageId)
  const payment: Payment = JSON.parse(paymentStr)
  const requestedAt = messageId.split('-')[0]!

  payment.requestedAt = new Date(Number(requestedAt)).toISOString()
  
  const payload = JSON.stringify(payment)
  
  while (true) {
    await semaphore.acquire()

    try {
      const { success, isDuplicated } = await makePostPayment(payload, defaultService)

      if (success) {
        const amount = payment.amount - (payment.amount * defaultService.tax)
        redis.send('TS.ADD', [`payment:${defaultService.name}:amount`, requestedAt, amount.toString()])
        redis.send('TS.ADD', [`payment:${defaultService.name}:count`, requestedAt, '1'])
      }

      if (success || isDuplicated) {
        semaphore.success()        
        break
      } else {        
        semaphore.fail()
      }
    } catch (err) {
      console.log(err)
    } finally {
      semaphore.release()
    }
  }
}