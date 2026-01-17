import { useEffect, useState } from 'react';
import { api } from '../api/client';
import type { Execution } from '../api/client';

export default function Executions() {
  const [executions, setExecutions] = useState<Execution[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [selectedExecution, setSelectedExecution] = useState<Execution | null>(null);

  useEffect(() => {
    fetchExecutions();
  }, []);

  async function fetchExecutions() {
    try {
      setLoading(true);
      const response = await api.getExecutions();
      setExecutions(response.data);
      setError(null);
    } catch (err) {
      setError('Failed to load executions');
      console.error(err);
    } finally {
      setLoading(false);
    }
  }

  if (loading) {
    return (
      <div className="flex items-center justify-center h-64">
        <div className="text-gray-500">Loading...</div>
      </div>
    );
  }

  if (error) {
    return (
      <div className="bg-red-50 text-red-700 p-4 rounded-lg">
        {error}
        <button onClick={fetchExecutions} className="ml-4 underline">
          Retry
        </button>
      </div>
    );
  }

  return (
    <div className="space-y-6">
      <div className="flex justify-between items-center">
        <h1 className="text-2xl font-bold text-gray-900">Executions</h1>
        <button
          onClick={fetchExecutions}
          className="px-4 py-2 bg-gray-100 hover:bg-gray-200 rounded-lg text-gray-700 transition-colors"
        >
          Refresh
        </button>
      </div>

      <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
        {/* Executions List */}
        <div className="lg:col-span-2">
          {executions.length === 0 ? (
            <div className="bg-white rounded-lg shadow p-8 text-center">
              <p className="text-gray-500">No executions found</p>
              <p className="text-sm text-gray-400 mt-2">
                Trigger a workflow to see execution history
              </p>
            </div>
          ) : (
            <div className="bg-white rounded-lg shadow overflow-hidden">
              <table className="min-w-full divide-y divide-gray-200">
                <thead className="bg-gray-50">
                  <tr>
                    <th className="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">
                      Workflow
                    </th>
                    <th className="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">
                      Status
                    </th>
                    <th className="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">
                      Trigger
                    </th>
                    <th className="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">
                      Started
                    </th>
                    <th className="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">
                      Duration
                    </th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-gray-200">
                  {executions.map((exec) => (
                    <tr
                      key={exec.id}
                      onClick={() => setSelectedExecution(exec)}
                      className={`cursor-pointer hover:bg-gray-50 ${
                        selectedExecution?.id === exec.id ? 'bg-blue-50' : ''
                      }`}
                    >
                      <td className="px-4 py-3 text-sm text-gray-900">
                        {exec.workflow_name}
                      </td>
                      <td className="px-4 py-3">
                        <StatusBadge status={exec.status} />
                      </td>
                      <td className="px-4 py-3 text-sm text-gray-500">
                        {exec.trigger_type}
                      </td>
                      <td className="px-4 py-3 text-sm text-gray-500">
                        {new Date(exec.started_at).toLocaleString()}
                      </td>
                      <td className="px-4 py-3 text-sm text-gray-500">
                        {exec.duration_ms ? `${exec.duration_ms}ms` : '-'}
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}
        </div>

        {/* Execution Details */}
        <div className="lg:col-span-1">
          {selectedExecution ? (
            <ExecutionDetails execution={selectedExecution} />
          ) : (
            <div className="bg-white rounded-lg shadow p-6 text-center text-gray-500">
              Select an execution to view details
            </div>
          )}
        </div>
      </div>
    </div>
  );
}

function ExecutionDetails({ execution }: { execution: Execution }) {
  return (
    <div className="bg-white rounded-lg shadow p-6 space-y-4">
      <h2 className="text-lg font-semibold text-gray-900">Execution Details</h2>

      <div className="space-y-2">
        <div>
          <span className="text-sm text-gray-500">ID:</span>
          <p className="text-sm font-mono text-gray-900 break-all">{execution.id}</p>
        </div>
        <div>
          <span className="text-sm text-gray-500">Workflow:</span>
          <p className="text-sm text-gray-900">{execution.workflow_name}</p>
        </div>
        <div>
          <span className="text-sm text-gray-500">Status:</span>
          <p className="mt-1"><StatusBadge status={execution.status} /></p>
        </div>
        {execution.error && (
          <div>
            <span className="text-sm text-gray-500">Error:</span>
            <p className="text-sm text-red-600 bg-red-50 p-2 rounded mt-1">
              {execution.error}
            </p>
          </div>
        )}
      </div>

      {/* Steps */}
      <div>
        <h3 className="text-sm font-medium text-gray-700 mb-2">Steps</h3>
        {execution.steps?.length > 0 ? (
          <div className="space-y-2">
            {execution.steps.map((step, index) => (
              <div
                key={step.step_id}
                className="border border-gray-200 rounded p-3 text-sm"
              >
                <div className="flex items-center justify-between">
                  <span className="font-medium text-gray-900">
                    {index + 1}. {step.step_name}
                  </span>
                  <StatusBadge status={step.status} />
                </div>
                <div className="text-gray-500 text-xs mt-1">
                  Type: {step.type}
                  {step.duration_ms && ` • ${step.duration_ms}ms`}
                </div>
                {step.error && (
                  <div className="text-red-600 text-xs mt-1 bg-red-50 p-1 rounded">
                    {step.error}
                  </div>
                )}
              </div>
            ))}
          </div>
        ) : (
          <p className="text-sm text-gray-500">No steps recorded</p>
        )}
      </div>

      {/* Input/Output */}
      <div>
        <h3 className="text-sm font-medium text-gray-700 mb-2">Input</h3>
        <pre className="bg-gray-50 p-2 rounded text-xs overflow-auto max-h-32">
          {JSON.stringify(execution.input, null, 2)}
        </pre>
      </div>
      {execution.output && Object.keys(execution.output).length > 0 && (
        <div>
          <h3 className="text-sm font-medium text-gray-700 mb-2">Output</h3>
          <pre className="bg-gray-50 p-2 rounded text-xs overflow-auto max-h-32">
            {JSON.stringify(execution.output, null, 2)}
          </pre>
        </div>
      )}
    </div>
  );
}

function StatusBadge({ status }: { status: string }) {
  const colors: Record<string, string> = {
    completed: 'bg-green-100 text-green-800',
    running: 'bg-blue-100 text-blue-800',
    pending: 'bg-yellow-100 text-yellow-800',
    failed: 'bg-red-100 text-red-800',
    cancelled: 'bg-gray-100 text-gray-800',
    skipped: 'bg-gray-100 text-gray-600',
  };

  return (
    <span className={`px-2 py-1 text-xs font-medium rounded-full ${colors[status] || 'bg-gray-100 text-gray-800'}`}>
      {status}
    </span>
  );
}
