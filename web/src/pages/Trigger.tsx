import { useEffect, useState } from 'react';
import { api } from '../api/client';
import type { Workflow } from '../api/client';

type TriggerType = 'webhook' | 'event' | 'test';

export default function Trigger() {
  const [workflows, setWorkflows] = useState<Workflow[]>([]);
  const [loading, setLoading] = useState(true);
  const [triggerType, setTriggerType] = useState<TriggerType>('webhook');
  const [selectedWorkflow, setSelectedWorkflow] = useState<Workflow | null>(null);
  const [webhookPath, setWebhookPath] = useState('');
  const [eventType, setEventType] = useState('');
  const [eventSource, setEventSource] = useState('');
  const [payload, setPayload] = useState('{\n  \n}');
  const [result, setResult] = useState<{ success: boolean; data: unknown } | null>(null);
  const [submitting, setSubmitting] = useState(false);

  useEffect(() => {
    async function fetchWorkflows() {
      try {
        const response = await api.getWorkflows();
        setWorkflows(response.data);
      } catch (error) {
        console.error('Failed to fetch workflows:', error);
      } finally {
        setLoading(false);
      }
    }
    fetchWorkflows();
  }, []);

  useEffect(() => {
    if (selectedWorkflow?.trigger.type === 'webhook') {
      const path = selectedWorkflow.trigger.config.path as string;
      if (path) {
        setWebhookPath(path);
      }
    }
  }, [selectedWorkflow]);

  async function handleSubmit(e: React.FormEvent) {
    e.preventDefault();
    setSubmitting(true);
    setResult(null);

    try {
      let data: unknown;
      const parsedPayload = JSON.parse(payload);

      switch (triggerType) {
        case 'webhook':
          data = await api.triggerWebhook(webhookPath, parsedPayload);
          break;
        case 'event':
          data = await api.publishEvent(eventType, eventSource, parsedPayload);
          break;
        case 'test':
          if (!selectedWorkflow) {
            throw new Error('Please select a workflow');
          }
          data = await api.testWorkflow(selectedWorkflow.id, parsedPayload);
          break;
      }

      setResult({ success: true, data });
    } catch (error) {
      setResult({
        success: false,
        data: error instanceof Error ? error.message : 'Unknown error',
      });
    } finally {
      setSubmitting(false);
    }
  }

  if (loading) {
    return (
      <div className="flex items-center justify-center h-64">
        <div className="text-gray-500">Loading...</div>
      </div>
    );
  }

  return (
    <div className="space-y-6">
      <h1 className="text-2xl font-bold text-gray-900">Trigger Workflow</h1>

      <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
        {/* Trigger Form */}
        <div className="bg-white rounded-lg shadow p-6">
          <form onSubmit={handleSubmit} className="space-y-4">
            {/* Trigger Type Selection */}
            <div>
              <label className="block text-sm font-medium text-gray-700 mb-2">
                Trigger Type
              </label>
              <div className="flex gap-2">
                {(['webhook', 'event', 'test'] as TriggerType[]).map((type) => (
                  <button
                    key={type}
                    type="button"
                    onClick={() => setTriggerType(type)}
                    className={`px-4 py-2 rounded-lg capitalize transition-colors ${
                      triggerType === type
                        ? 'bg-blue-600 text-white'
                        : 'bg-gray-100 text-gray-700 hover:bg-gray-200'
                    }`}
                  >
                    {type}
                  </button>
                ))}
              </div>
            </div>

            {/* Webhook Path */}
            {triggerType === 'webhook' && (
              <div>
                <label className="block text-sm font-medium text-gray-700 mb-1">
                  Webhook Path
                </label>
                <div className="flex items-center">
                  <span className="text-gray-500 text-sm mr-1">/api/v1/webhook/</span>
                  <input
                    type="text"
                    value={webhookPath}
                    onChange={(e) => setWebhookPath(e.target.value)}
                    placeholder="path/to/webhook"
                    className="flex-1 px-3 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-blue-500"
                    required
                  />
                </div>
              </div>
            )}

            {/* Event Type & Source */}
            {triggerType === 'event' && (
              <>
                <div>
                  <label className="block text-sm font-medium text-gray-700 mb-1">
                    Event Type
                  </label>
                  <input
                    type="text"
                    value={eventType}
                    onChange={(e) => setEventType(e.target.value)}
                    placeholder="order.created"
                    className="w-full px-3 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-blue-500"
                    required
                  />
                </div>
                <div>
                  <label className="block text-sm font-medium text-gray-700 mb-1">
                    Event Source
                  </label>
                  <input
                    type="text"
                    value={eventSource}
                    onChange={(e) => setEventSource(e.target.value)}
                    placeholder="shopify"
                    className="w-full px-3 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-blue-500"
                    required
                  />
                </div>
              </>
            )}

            {/* Workflow Selection for Test */}
            {triggerType === 'test' && (
              <div>
                <label className="block text-sm font-medium text-gray-700 mb-1">
                  Select Workflow
                </label>
                <select
                  value={selectedWorkflow?.id || ''}
                  onChange={(e) => {
                    const wf = workflows.find((w) => w.id === e.target.value);
                    setSelectedWorkflow(wf || null);
                  }}
                  className="w-full px-3 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-blue-500"
                  required
                >
                  <option value="">-- Select a workflow --</option>
                  {workflows.map((wf) => (
                    <option key={wf.id} value={wf.id}>
                      {wf.name} ({wf.status})
                    </option>
                  ))}
                </select>
              </div>
            )}

            {/* Payload */}
            <div>
              <label className="block text-sm font-medium text-gray-700 mb-1">
                Payload (JSON)
              </label>
              <textarea
                value={payload}
                onChange={(e) => setPayload(e.target.value)}
                rows={8}
                className="w-full px-3 py-2 border border-gray-300 rounded-lg font-mono text-sm focus:ring-2 focus:ring-blue-500 focus:border-blue-500"
                placeholder='{"key": "value"}'
              />
            </div>

            {/* Submit Button */}
            <button
              type="submit"
              disabled={submitting}
              className="w-full px-4 py-2 bg-blue-600 hover:bg-blue-700 disabled:bg-blue-400 text-white rounded-lg transition-colors"
            >
              {submitting ? 'Triggering...' : 'Trigger'}
            </button>
          </form>
        </div>

        {/* Result Panel */}
        <div className="bg-white rounded-lg shadow p-6">
          <h2 className="text-lg font-semibold text-gray-900 mb-4">Result</h2>
          {result ? (
            <div
              className={`p-4 rounded-lg ${
                result.success ? 'bg-green-50' : 'bg-red-50'
              }`}
            >
              <div className="flex items-center gap-2 mb-2">
                <span
                  className={`text-lg ${
                    result.success ? 'text-green-600' : 'text-red-600'
                  }`}
                >
                  {result.success ? '✓' : '✗'}
                </span>
                <span
                  className={`font-medium ${
                    result.success ? 'text-green-800' : 'text-red-800'
                  }`}
                >
                  {result.success ? 'Success' : 'Error'}
                </span>
              </div>
              <pre className="text-sm overflow-auto max-h-96 bg-white p-3 rounded border">
                {JSON.stringify(result.data, null, 2)}
              </pre>
            </div>
          ) : (
            <div className="text-gray-500 text-center py-8">
              Trigger a workflow to see the result
            </div>
          )}

          {/* Quick Templates */}
          <div className="mt-6">
            <h3 className="text-sm font-medium text-gray-700 mb-2">
              Quick Templates
            </h3>
            <div className="flex flex-wrap gap-2">
              <button
                type="button"
                onClick={() =>
                  setPayload(JSON.stringify({ order: { id: '12345', total: 99.99 } }, null, 2))
                }
                className="px-3 py-1 text-sm bg-gray-100 hover:bg-gray-200 rounded transition-colors"
              >
                Order
              </button>
              <button
                type="button"
                onClick={() =>
                  setPayload(JSON.stringify({ user: { id: '1', name: 'John' } }, null, 2))
                }
                className="px-3 py-1 text-sm bg-gray-100 hover:bg-gray-200 rounded transition-colors"
              >
                User
              </button>
              <button
                type="button"
                onClick={() =>
                  setPayload(JSON.stringify({ event: 'test', data: {} }, null, 2))
                }
                className="px-3 py-1 text-sm bg-gray-100 hover:bg-gray-200 rounded transition-colors"
              >
                Event
              </button>
            </div>
          </div>
        </div>
      </div>

      {/* Available Workflows */}
      <div className="bg-white rounded-lg shadow p-6">
        <h2 className="text-lg font-semibold text-gray-900 mb-4">
          Available Webhook Workflows
        </h2>
        <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
          {workflows
            .filter((w) => w.trigger.type === 'webhook')
            .map((wf) => (
              <div
                key={wf.id}
                onClick={() => {
                  setTriggerType('webhook');
                  setWebhookPath(wf.trigger.config.path as string);
                  setSelectedWorkflow(wf);
                }}
                className="p-4 border border-gray-200 rounded-lg cursor-pointer hover:border-blue-500 hover:bg-blue-50 transition-colors"
              >
                <div className="font-medium text-gray-900">{wf.name}</div>
                <div className="text-sm text-gray-500 mt-1">
                  /api/v1/webhook/{wf.trigger.config.path as string}
                </div>
                <div className="mt-2">
                  <span
                    className={`px-2 py-0.5 text-xs rounded-full ${
                      wf.status === 'active'
                        ? 'bg-green-100 text-green-800'
                        : 'bg-gray-100 text-gray-800'
                    }`}
                  >
                    {wf.status}
                  </span>
                </div>
              </div>
            ))}
        </div>
      </div>
    </div>
  );
}
