export class ReaderProgressQueue {
  private tail: Promise<void> = Promise.resolve();
  private savedKey: string | null = null;
  private pending: {
    key: string;
    task: Promise<void>;
  } | null = null;

  enqueue(
    key: string,
    write: () => Promise<void>,
    valid: () => boolean
  ): Promise<void> {
    if (!valid()) {
      return Promise.reject(
        new DOMException("Session changed", "AbortError")
      );
    }

    if (this.pending?.key === key) {
      return this.pending.task;
    }

    const task = this.tail.catch(() => {}).then(async () => {
      if (!valid()) {
        throw new DOMException("Session changed", "AbortError");
      }

      if (this.savedKey === key) return;

      this.savedKey = null;

      await write();

      if (!valid()) {
        throw new DOMException("Session changed", "AbortError");
      }

      this.savedKey = key;
    });

    this.tail = task;
    this.pending = { key, task };

    const clear = () => {
      if (this.pending?.task === task) {
        this.pending = null;
      }
    };

    void task.then(clear, clear);

    return task;
  }
}
