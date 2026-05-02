export type FileInfo = {
  id: number
  name: string
  size: number
  created_at: string
}

export async function listFiles(): Promise<FileInfo[]> {
  const r = await fetch('/files')
  if (!r.ok) throw new Error(`list failed: ${r.status}`)
  return r.json()
}

export async function deleteFile(name: string): Promise<void> {
  const r = await fetch(`/files/${encodeURIComponent(name)}`, { method: 'DELETE' })
  if (!r.ok) throw new Error(`delete failed: ${r.status}`)
}
