import type { Turn } from './gateway'

export type Conversation = { id: string; turns: Turn[] }
export interface History {
  active: string
  chats: Conversation[]
}

export function openHistory(userId: number) {
  const db = new Promise<IDBDatabase>((resolve, reject) => {
    const request = indexedDB.open('online-chat', 1)
    request.onupgradeneeded = () => request.result.createObjectStore('history')
    request.onsuccess = () => resolve(request.result)
    request.onerror = () => reject(request.error)
  })
  return {
    async load(): Promise<History | undefined> {
      const connection = await db
      return new Promise((resolve, reject) => {
        const read = connection.transaction('history').objectStore('history').get(userId)
        read.onsuccess = () => resolve(read.result)
        read.onerror = () => reject(read.error)
      })
    },
    async save(value: History) {
      const connection = await db
      return new Promise<void>((resolve, reject) => {
        const tx = connection.transaction('history', 'readwrite')
        tx.oncomplete = () => resolve()
        tx.onabort = () => reject(tx.error)
        tx.objectStore('history').put(value, userId)
      })
    },
    close() {
      void db.then(
        (connection) => connection.close(),
        () => {}
      )
    }
  }
}
