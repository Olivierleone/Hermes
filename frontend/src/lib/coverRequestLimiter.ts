/**
 * Maximum concurrent missing-cover status requests.
 */
export const MAX_CONCURRENT_COVER_REQUESTS = 4;

/**
 * Maximum duration of an active cover status request.
 */
export const COVER_REQUEST_TIMEOUT = 10000;

/**
 * Coordinates asynchronous requests using a bounded FIFO queue.
 * Cancelled waiting requests are removed immediately.
 */
export class RequestLimiter {
  private active = 0;
  private queue: Array<() => void> = [];

  constructor(
    private readonly limit: number
  ) {
    if (!Number.isInteger(limit) || limit < 1) {
      throw new Error("Invalid request concurrency limit");
    }
  }

  /**
   * Runs an asynchronous task when a concurrency slot is
   * available. Releases the slot after success or failure.
   */
  run<T>(
    task: () => Promise<T>,
    signal?: AbortSignal
  ): Promise<T> {
    return new Promise<T>((resolve, reject) => {
      if (signal?.aborted) {
        reject(new DOMException("Aborted", "AbortError"));
        return;
      }

      /**
       * Removes a cancelled request from the waiting queue.
       */
      const abort = () => {
        const index = this.queue.indexOf(start);

        if (index !== -1) {
          this.queue.splice(index, 1);
        }

        signal?.removeEventListener("abort", abort);
        reject(new DOMException("Aborted", "AbortError"));
      };

      /**
       * Starts a queued task and releases its slot afterward.
       */
      const start = () => {
        signal?.removeEventListener("abort", abort);

        if (signal?.aborted) {
          reject(new DOMException("Aborted", "AbortError"));
          this.drain();
          return;
        }

        this.active++;

        void Promise.resolve()
          .then(task)
          .then(resolve, reject)
          .finally(() => {
            this.active--;
            this.drain();
          });
      };

      signal?.addEventListener("abort", abort, {
        once: true,
      });

      this.queue.push(start);
      this.drain();
    });
  }

  /**
   * Starts waiting requests while concurrency slots remain.
   */
  private drain() {
    while (
      this.active < this.limit &&
      this.queue.length > 0
    ) {
      this.queue.shift()?.();
    }
  }
}

/**
 * Shared limiter for all visible cover status requests
 * within the current frontend instance.
 */
export const coverRequestLimiter = new RequestLimiter(
  MAX_CONCURRENT_COVER_REQUESTS
);
