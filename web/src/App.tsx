import { useEffect, useState } from 'react'
import { deleteFile, listFiles, type FileInfo } from './api'
import FileList from './FileList'
import UploadZone from './UploadZone'

export default function App() {
  const [files, setFiles] = useState<FileInfo[] | null>(null)
  const [error, setError] = useState<string | null>(null)

  async function refresh() {
    try {
      const list = await listFiles()
      list.sort((a, b) => b.created_at.localeCompare(a.created_at))
      setFiles(list)
      setError(null)
    } catch (e) {
      setError(String(e))
    }
  }

  useEffect(() => {
    refresh()
  }, [])

  async function handleDelete(name: string) {
    if (!confirm(`Supprimer ${name} ?`)) return
    try {
      await deleteFile(name)
      refresh()
    } catch (e) {
      setError(String(e))
    }
  }

  return (
    <main className="mx-auto max-w-3xl px-4 py-10 text-zinc-900">
      <h1 className="mb-6 text-lg font-medium">filebox</h1>
      {error && <p className="mb-4 text-sm text-red-700">{error}</p>}
      <UploadZone onComplete={refresh} />
      {files === null ? (
        <p className="text-sm text-zinc-500">loading…</p>
      ) : (
        <FileList files={files} onDelete={handleDelete} />
      )}
    </main>
  )
}
