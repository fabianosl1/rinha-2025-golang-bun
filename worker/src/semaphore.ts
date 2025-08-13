const TIMEOUT_DEFAULT = 10
const TIMEOUT_MAX = 500

export class ConcurrencySemaphore {    
    private current: number = 0
    private queue: Array<(value: unknown) => void> = []
    private paused: boolean = false
    private timeout: number = TIMEOUT_DEFAULT
    private timeoutMax: number = TIMEOUT_MAX

  constructor(private readonly max: number = 50) {}

  capacity() {
    return this.max - this.queue.length
  }
  
  async acquire() {
    if (this.paused) {      
      await new Promise(resolve => {
        const check = () => {
          if (!this.paused) return resolve(null)
          setTimeout(check, 1)
        }

        check()
      })
    }

    if (this.current < this.max) {
      this.current++
      return Promise.resolve()
    }

    return new Promise(resolve => {
      this.queue.push(resolve)
    })
  }

  release() {
    this.current--
    if (this.queue.length > 0 && !this.paused) {
      this.current++
      const resolve = this.queue.shift()
      if (resolve) resolve(null)
    }
  }

  fail() {
    this.pause(this.timeout)
    this.timeout = Math.min(this.timeout * 2, this.timeoutMax)
  }

  success() {
    this.timeout = TIMEOUT_DEFAULT
  }

  private pause(ms: number) {
    this.paused = true
    if (ms) {
      setTimeout(() => this.resume(), ms)
    }
  }

  private resume() {
    this.paused = false

    while (this.queue.length > 0 && this.current < this.max) {
      this.current++
      const resolve = this.queue.shift()
      if (resolve) resolve(null)
    }
  }
}
