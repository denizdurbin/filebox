export type FileInfo = {
  id: number
  name: string
  size: number
  created_at: string
}

async function bodyError(r: Response, fallback: string): Promise<Error> {
  const text = (await r.text()).trim()
  return new Error(text || `${fallback}: ${r.status}`)
}

export async function listFiles(): Promise<FileInfo[]> {
  const r = await fetch('/files')
  if (!r.ok) throw await bodyError(r, 'list failed')
  return r.json()
}

export async function deleteFile(name: string): Promise<void> {
  const r = await fetch(`/files/${encodeURIComponent(name)}`, { method: 'DELETE' })
  if (!r.ok) throw await bodyError(r, 'delete failed')
}

export type UploadProgress = { loaded: number; total: number }

export type UploadHandle = {
  promise: Promise<FileInfo>
  cancel: () => void
}

export function uploadFile(file: File, onProgress: (p: UploadProgress) => void): UploadHandle {
  const xhr = new XMLHttpRequest()
  const promise = new Promise<FileInfo>((resolve, reject) => {
    xhr.upload.onprogress = (e) => {
      if (e.lengthComputable) onProgress({ loaded: e.loaded, total: e.total })
    }
    xhr.onload = () => {
      if (xhr.status >= 200 && xhr.status < 300) {
        try {
          resolve(JSON.parse(xhr.responseText))
        } catch (err) {
          reject(err)
        }
      } else {
        reject(new Error(xhr.responseText.trim() || `upload failed: ${xhr.status}`))
      }
    }
    xhr.onerror = () => reject(new Error('network error'))
    xhr.onabort = () => reject(new Error('cancelled'))
    const fd = new FormData()
    fd.append('file', file)
    xhr.open('POST', '/files')
    xhr.send(fd)
  })
  return { promise, cancel: () => xhr.abort() }
}
