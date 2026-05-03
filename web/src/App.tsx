import { useEffect, useState } from 'react'
import { deleteFile, listFiles, type FileInfo } from './api'
import FileList from './FileList'
import UploadZone from './UploadZone'
import { errorMessage } from './format'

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
      setError(errorMessage(e))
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
      setError(errorMessage(e))
    }
  }

  return (
    <main className="mx-auto max-w-3xl px-4 py-10 text-zinc-900">
      <header className="mb-6 flex items-baseline justify-between">
        <h1 className="text-lg font-medium">filebox</h1>
        <div className="text-sm text-zinc-500">
          {files !== null && (
            <span>
              {files.length} {files.length === 1 ? 'file' : 'files'}
            </span>
          )}
          <button
            type="button"
            onClick={refresh}
            className="ml-3 text-blue-700 hover:underline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-blue-700"
          >
            refresh
          </button>
        </div>
      </header>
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
