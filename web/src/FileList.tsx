import type { FileInfo } from './api'
import { formatDate, humanBytes } from './format'

type Props = {
  files: FileInfo[]
  onDelete: (name: string) => void
}

export default function FileList({ files, onDelete }: Props) {
  if (files.length === 0) {
    return <p className="text-sm text-zinc-500">No files.</p>
  }
  return (
    <table className="w-full text-sm">
      <thead className="text-left text-zinc-500">
        <tr className="border-b border-zinc-200">
          <th className="py-2 pr-4 font-normal">name</th>
          <th className="py-2 pr-4 font-normal">size</th>
          <th className="py-2 pr-4 font-normal">date</th>
          <th className="py-2"><span className="sr-only">actions</span></th>
        </tr>
      </thead>
      <tbody>
        {files.map((f) => (
          <tr key={f.id} className="border-b border-zinc-100">
            <td className="py-2 pr-4">
              <a
                href={`/files/${encodeURIComponent(f.name)}`}
                className="text-blue-700 hover:underline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-blue-700"
              >
                {f.name}
              </a>
            </td>
            <td className="py-2 pr-4 font-mono text-zinc-500">{humanBytes(f.size)}</td>
            <td className="py-2 pr-4 font-mono text-zinc-500">{formatDate(f.created_at)}</td>
            <td className="py-2 text-right">
              <button
                type="button"
                onClick={() => onDelete(f.name)}
                className="text-red-700 hover:underline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-blue-700"
              >
                delete
              </button>
            </td>
          </tr>
        ))}
      </tbody>
    </table>
  )
}
