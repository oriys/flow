import { useEffect, useState } from 'react';
import { Link } from 'react-router-dom';
import { api } from '../api/client';
import type { Execution } from '../api/client';

interface Stats {
  totalWorkflows: number;
  activeWorkflows: number;
  totalExecutions: number;
  successRate: number;
  recentExecutions: Execution[];
}

export default function Dashboard() {
  const [stats, setStats] = useState<Stats>({
    totalWorkflows: 0,
    activeWorkflows: 0,
    totalExecutions: 0,
    successRate: 0,
    recentExecutions: [],
  });
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    async function fetchStats() {
      try {
        const [workflows, executions] = await Promise.all([
          api.getWorkflows(),
          api.getExecutions(),
        ]);

        const activeCount = workflows.data.filter(w => w.status === 'active').length;
        const completedCount = executions.data.filter(e => e.status === 'completed').length;
        const successRate = executions.total > 0
          ? Math.round((completedCount / executions.total) * 100)
          : 0;

        setStats({
          totalWorkflows: workflows.total,
          activeWorkflows: activeCount,
          totalExecutions: executions.total,
          successRate,
          recentExecutions: executions.data.slice(0, 5),
        });
      } catch (error) {
        console.error('Failed to fetch stats:', error);
      } finally {
        setLoading(false);
      }
    }

    fetchStats();
  }, []);

  if (loading) {
    return (
      <div className="flex items-center justify-center h-64">
        <div className="text-gray-500">Loading...</div>
      </div>
    );
  }

  return (
    <div className="space-y-6">
      <h1 className="text-2xl font-bold text-gray-900">Dashboard</h1>

      {/* Stats Cards */}
      <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4">
        <StatCard
          title="Total Workflows"
          value={stats.totalWorkflows}
          icon="📋"
        />
        <StatCard
          title="Active Workflows"
          value={stats.activeWorkflows}
          icon="✅"
          className="bg-green-50"
        />
        <StatCard
          title="Total Executions"
          value={stats.totalExecutions}
          icon="🔄"
        />
        <StatCard
          title="Success Rate"
          value={`${stats.successRate}%`}
          icon="📊"
          className="bg-blue-50"
        />
      </div>

      {/* Recent Executions */}
      <div className="bg-white rounded-lg shadow p-6">
        <div className="flex justify-between items-center mb-4">
          <h2 className="text-lg font-semibold text-gray-900">Recent Executions</h2>
          <Link to="/executions" className="text-blue-600 hover:text-blue-800 text-sm">
            View all
          </Link>
        </div>
        {stats.recentExecutions.length === 0 ? (
          <p className="text-gray-500 text-center py-4">No executions yet</p>
        ) : (
          <div className="overflow-x-auto">
            <table className="min-w-full divide-y divide-gray-200">
              <thead>
                <tr>
                  <th className="px-4 py-2 text-left text-xs font-medium text-gray-500 uppercase">Workflow</th>
                  <th className="px-4 py-2 text-left text-xs font-medium text-gray-500 uppercase">Status</th>
                  <th className="px-4 py-2 text-left text-xs font-medium text-gray-500 uppercase">Trigger</th>
                  <th className="px-4 py-2 text-left text-xs font-medium text-gray-500 uppercase">Started</th>
                  <th className="px-4 py-2 text-left text-xs font-medium text-gray-500 uppercase">Duration</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-gray-200">
                {stats.recentExecutions.map((exec) => (
                  <tr key={exec.id}>
                    <td className="px-4 py-2 text-sm text-gray-900">{exec.workflow_name}</td>
                    <td className="px-4 py-2">
                      <StatusBadge status={exec.status} />
                    </td>
                    <td className="px-4 py-2 text-sm text-gray-500">{exec.trigger_type}</td>
                    <td className="px-4 py-2 text-sm text-gray-500">
                      {new Date(exec.started_at).toLocaleString()}
                    </td>
                    <td className="px-4 py-2 text-sm text-gray-500">
                      {exec.duration_ms ? `${exec.duration_ms}ms` : '-'}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </div>

      {/* Quick Actions */}
      <div className="bg-white rounded-lg shadow p-6">
        <h2 className="text-lg font-semibold text-gray-900 mb-4">Quick Actions</h2>
        <div className="flex gap-4">
          <Link
            to="/workflows"
            className="px-4 py-2 bg-gray-100 hover:bg-gray-200 rounded-lg text-gray-700 transition-colors"
          >
            Manage Workflows
          </Link>
          <Link
            to="/trigger"
            className="px-4 py-2 bg-blue-600 hover:bg-blue-700 rounded-lg text-white transition-colors"
          >
            Trigger Workflow
          </Link>
        </div>
      </div>
    </div>
  );
}

function StatCard({ title, value, icon, className = '' }: {
  title: string;
  value: string | number;
  icon: string;
  className?: string;
}) {
  return (
    <div className={`bg-white rounded-lg shadow p-6 ${className}`}>
      <div className="flex items-center justify-between">
        <div>
          <p className="text-sm text-gray-500">{title}</p>
          <p className="text-2xl font-bold text-gray-900">{value}</p>
        </div>
        <span className="text-3xl">{icon}</span>
      </div>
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
  };

  return (
    <span className={`px-2 py-1 text-xs font-medium rounded-full ${colors[status] || 'bg-gray-100 text-gray-800'}`}>
      {status}
    </span>
  );
}
