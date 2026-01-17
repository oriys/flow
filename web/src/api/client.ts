const API_BASE = '/api/v1';

export interface Workflow {
  id: string;
  name: string;
  description: string;
  version: number;
  status: 'active' | 'inactive' | 'draft';
  trigger: {
    type: 'webhook' | 'cron' | 'event';
    config: Record<string, unknown>;
  };
  conditions: Array<{
    id: string;
    name: string;
    expression: string;
  }>;
  actions: Array<{
    id: string;
    name: string;
    type: string;
    config: Record<string, unknown>;
  }>;
  tags: string[];
  created_at: string;
  updated_at: string;
}

export interface Execution {
  id: string;
  workflow_id: string;
  workflow_name: string;
  status: 'pending' | 'running' | 'completed' | 'failed' | 'cancelled';
  trigger_type: string;
  input: Record<string, unknown>;
  output: Record<string, unknown>;
  steps: Array<{
    step_id: string;
    step_name: string;
    type: string;
    status: string;
    error?: string;
    started_at: string;
    completed_at?: string;
    duration_ms?: number;
  }>;
  error?: string;
  started_at: string;
  completed_at?: string;
  duration_ms?: number;
}

export interface ListResponse<T> {
  data: T[];
  total: number;
  page: number;
  size: number;
}

export const api = {
  async getWorkflows(): Promise<ListResponse<Workflow>> {
    const res = await fetch(`${API_BASE}/workflows`);
    return res.json();
  },

  async getWorkflow(id: string): Promise<Workflow> {
    const res = await fetch(`${API_BASE}/workflows/${id}`);
    return res.json();
  },

  async activateWorkflow(id: string): Promise<Workflow> {
    const res = await fetch(`${API_BASE}/workflows/${id}/activate`, { method: 'POST' });
    return res.json();
  },

  async deactivateWorkflow(id: string): Promise<Workflow> {
    const res = await fetch(`${API_BASE}/workflows/${id}/deactivate`, { method: 'POST' });
    return res.json();
  },

  async deleteWorkflow(id: string): Promise<void> {
    await fetch(`${API_BASE}/workflows/${id}`, { method: 'DELETE' });
  },

  async testWorkflow(id: string, input: Record<string, unknown>): Promise<unknown> {
    const res = await fetch(`${API_BASE}/workflows/${id}/test`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(input),
    });
    return res.json();
  },

  async getExecutions(workflowId?: string): Promise<ListResponse<Execution>> {
    const params = workflowId ? `?workflow_id=${workflowId}` : '';
    const res = await fetch(`${API_BASE}/executions${params}`);
    return res.json();
  },

  async getExecution(id: string): Promise<Execution> {
    const res = await fetch(`${API_BASE}/executions/${id}`);
    return res.json();
  },

  async triggerWebhook(path: string, data: Record<string, unknown>): Promise<unknown> {
    const res = await fetch(`${API_BASE}/webhook/${path}`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(data),
    });
    return res.json();
  },

  async publishEvent(type: string, source: string, data: Record<string, unknown>): Promise<unknown> {
    const res = await fetch(`${API_BASE}/events`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ type, source, data }),
    });
    return res.json();
  },
};
