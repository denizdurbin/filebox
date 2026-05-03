import { useState, type DragEvent } from 'react'
import { uploadFile } from './api'
import { errorMessage } from './format'

type Job = {
  id: string
  file: File
  loaded: number
  total: number
  status: 'uploading' | 'done' | 'error'
  error?: string
  cancel?: () => void
}

type Props = {
  onComplete: () => void
}

export default function UploadZone({ onComplete }: Props) {
  const [jobs, setJobs] = useState<Job[]>([])
  const [dragging, setDragging] = useState(false)

  function update(id: string, patch: Partial<Job>) {
    setJobs((prev) => prev.map((j) => (j.id === id ? { ...j, ...patch } : j)))
  }

  function start(files: FileList | File[]) {
    Array.from(files).forEach((file) => {
      const id = `${Date.now()}-${Math.random().toString(16).slice(2)}`
      const handle = uploadFile(file, (p) =>
        update(id, { loaded: p.loaded, total: p.total }),
      )
      setJobs((prev) => [
        ...prev,
        {
          id,
          file,
          loaded: 0,
          total: file.size,
          status: 'uploading',
          cancel: handle.cancel,
        },
      ])
      handle.promise.then(
        () => {
          update(id, { status: 'done', loaded: file.size })
          onComplete()
          setTimeout(
            () => setJobs((prev) => prev.filter((j) => j.id !== id)),
            800,
          )
        },
        (err: unknown) => {
          update(id, { status: 'error', error: errorMessage(err) })
        },
      )
    })
  }

  function dismiss(id: string) {
    setJobs((prev) => prev.filter((j) => j.id !== id))
  }

  function onDrop(e: DragEvent) {
    e.preventDefault()
    setDragging(false)
    if (e.dataTransfer.files.length) start(e.dataTransfer.files)
  }

  return (
    <div className="mb-8">
      <label
        className={
          'block cursor-pointer border border-dashed px-4 py-8 text-center text-sm ' +
          (dragging ? 'border-blue-700 bg-blue-50' : 'border-zinc-300')
        }
        onDragOver={(e) => {
          e.preventDefault()
          setDragging(true)
        }}
        onDragLeave={() => setDragging(false)}
        onDrop={onDrop}
      >
        <input
          type="file"
          multiple
          className="sr-only"
          onChange={(e) => {
            if (e.target.files) start(e.target.files)
            e.target.value = ''
          }}
        />
        <span className="text-zinc-700">
          drop files here or{' '}
          <span className="text-blue-700 underline">choose files</span>
        </span>
      </label>

      {jobs.length > 0 && (
        <ul className="mt-4 space-y-2">
          {jobs.map((j) => {
            const pct = Math.min(100, (j.loaded / Math.max(1, j.total)) * 100)
            return (
              <li key={j.id} className="text-sm">
                <div className="flex items-baseline justify-between gap-4">
                  <span className="truncate">{j.file.name}</span>
                  <span className="font-mono text-xs text-zinc-500 shrink-0">
                    {j.status === 'error'
                      ? 'failed'
                      : j.status === 'done'
                        ? 'done'
                        : `${Math.round(pct)}%`}
                  </span>
                </div>
                <div className="mt-1 flex items-center gap-3">
                  <div
                    role="progressbar"
                    aria-valuemin={0}
                    aria-valuemax={j.total}
                    aria-valuenow={j.loaded}
                    className="h-1 w-full bg-zinc-100"
                  >
                    <div
                      className={
                        'h-full ' +
                        (j.status === 'error' ? 'bg-red-700' : 'bg-blue-700')
                      }
                      style={{ width: `${pct}%` }}
                    />
                  </div>
                  {j.status === 'uploading' && (
                    <button
                      type="button"
                      onClick={() => j.cancel?.()}
                      className="text-xs text-zinc-500 hover:underline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-blue-700"
                    >
                      cancel
                    </button>
                  )}
                  {j.status === 'error' && (
                    <button
                      type="button"
                      onClick={() => dismiss(j.id)}
                      className="text-xs text-zinc-500 hover:underline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-blue-700"
                    >
                      dismiss
                    </button>
                  )}
                </div>
                {j.status === 'error' && (
                  <p className="mt-1 text-xs text-red-700">{j.error}</p>
                )}
              </li>
            )
          })}
        </ul>
      )}
    </div>
  )
}
