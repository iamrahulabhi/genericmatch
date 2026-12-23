export interface FamilyMedicine {
  id: string
  brand: string
  tablets_per_day: string
  started: string
  tabletsInPack?: number
}

export interface FamilyMember {
  id: string
  name: string
  medicines: FamilyMedicine[]
}

let database: Promise<IDBDatabase> | undefined

function openFamily() {
  database ??= new Promise((resolve, reject) => {
    const request = indexedDB.open('genericmatch-family', 1)
    request.onupgradeneeded = () => request.result.createObjectStore('records')
    request.onsuccess = () => {
      const db = request.result
      db.onversionchange = () => { db.close(); database = undefined }
      resolve(db)
    }
    request.onerror = () => reject(request.error)
  })
  return database
}

// The read and write share a transaction so edits in different tabs cannot
// overwrite each other with separate, stale snapshots.
export async function readFamily(update?: (members: FamilyMember[]) => FamilyMember[]) {
  const db = await openFamily()
  return new Promise<FamilyMember[]>((resolve, reject) => {
    const transaction = db.transaction('records', update ? 'readwrite' : 'readonly')
    const store = transaction.objectStore('records')
    const request = store.get('family')
    let members: FamilyMember[] = []
    request.onsuccess = () => {
      const current: FamilyMember[] = request.result ?? []
      members = update ? update(current) : current
      if (update) {
        if (members.length) store.put(members, 'family')
        else store.delete('family')
      }
    }
    transaction.oncomplete = () => resolve(members)
    transaction.onabort = () => reject(transaction.error ?? new Error('Family transaction aborted.'))
  })
}
