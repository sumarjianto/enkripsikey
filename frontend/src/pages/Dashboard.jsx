import React, { useState, useEffect } from 'react';
import api from '../utils/api';
import { ShieldCheck, Database, BarChart3, Key } from 'lucide-react';
import { LineChart, Line, XAxis, YAxis, CartesianGrid, Tooltip, Legend, ResponsiveContainer, Area, AreaChart } from 'recharts';

export default function Dashboard() {
    const [stats, setStats] = useState(null);
    const [traffic, setTraffic] = useState(null);
    const [recentLogs, setRecentLogs] = useState([]);

    useEffect(() => {
        async function fetchData() {
            try {
                const [statsRes, trafficRes, logsRes] = await Promise.all([
                    api.get('/dashboard-stats'),
                    api.get('/encryption-traffic'),
                    api.get('/audit-logs'),
                ]);
                setStats(statsRes.data);
                setTraffic(trafficRes.data);
                setRecentLogs((logsRes.data.data || []).slice(0, 5));
            } catch (err) {
                console.error("Failed to fetch dashboard data", err);
            }
        }
        fetchData();
    }, []);

    const actionColor = (action) => {
        const map = {
            'encrypt': 'bg-blue-50 text-blue-700 ring-blue-600/20',
            'decrypt': 'bg-green-50 text-green-700 ring-green-600/20',
            'tokenize': 'bg-indigo-50 text-indigo-700 ring-indigo-600/20',
            'detokenize': 'bg-green-50 text-green-700 ring-green-600/20',
            'rotate-key': 'bg-amber-50 text-amber-700 ring-amber-600/20',
            'generate-data-key': 'bg-gray-50 text-gray-700 ring-gray-600/20',
            'create-key': 'bg-green-50 text-green-700 ring-green-600/20',
            'rewrap': 'bg-amber-50 text-amber-700 ring-amber-600/20',
            'sign': 'bg-blue-50 text-blue-700 ring-blue-600/20',
            'verify': 'bg-green-50 text-green-700 ring-green-600/20',
        };
        return map[action] || 'bg-gray-50 text-gray-700 ring-gray-600/20';
    };

    // Build chart data from traffic API
    const chartData = traffic ? traffic.labels.map((label, i) => ({
        name: label,
        Encryptions: traffic.encrypts[i],
        Decryptions: traffic.decrypts[i],
    })) : [];

    return (
        <div className="space-y-6">
            {/* Stats Overview (3 cards like Filament SystemHealthWidget) */}
            <div className="grid grid-cols-1 md:grid-cols-3 gap-6">
                {/* Vault Status */}
                <div className="fi-card p-6">
                    <div className="flex items-center justify-between">
                        <div>
                            <p className="text-sm font-medium text-gray-500">KMS Provider Status</p>
                            <p className="mt-1 text-2xl font-semibold text-gray-900">
                                {stats ? (stats.vault_online ? 'Online' : 'Offline') : '...'} / {stats ? (stats.vault_sealed ? 'Sealed' : 'Unsealed') : '...'}
                            </p>
                        </div>
                        <div className={`rounded-full p-3 ${stats?.vault_online && !stats?.vault_sealed ? 'bg-green-50' : 'bg-red-50'}`}>
                            <ShieldCheck className={`h-6 w-6 ${stats?.vault_online && !stats?.vault_sealed ? 'text-green-600' : 'text-red-600'}`} />
                        </div>
                    </div>
                    <p className="mt-2 text-sm text-gray-500">
                        {stats?.vault_online && !stats?.vault_sealed ? 'Vault is connected and operational' : 'Vault requires attention'}
                    </p>
                </div>

                {/* Today's Operations */}
                <div className="fi-card p-6">
                    <div className="flex items-center justify-between">
                        <div>
                            <p className="text-sm font-medium text-gray-500">Today's Cryptographic Operations</p>
                            <p className="mt-1 text-2xl font-semibold text-gray-900">
                                {stats ? stats.today_operations : '...'}
                            </p>
                        </div>
                        <div className="rounded-full p-3 bg-indigo-50">
                            <BarChart3 className="h-6 w-6 text-indigo-600" />
                        </div>
                    </div>
                    <p className="mt-2 text-sm text-gray-500">Total encrypt/decrypt calls today</p>
                </div>

                {/* Total Tokens */}
                <div className="fi-card p-6">
                    <div className="flex items-center justify-between">
                        <div>
                            <p className="text-sm font-medium text-gray-500">Total Secure Tokens</p>
                            <p className="mt-1 text-2xl font-semibold text-gray-900">
                                {stats ? stats.total_tokens : '...'}
                            </p>
                        </div>
                        <div className="rounded-full p-3 bg-green-50">
                            <Key className="h-6 w-6 text-green-600" />
                        </div>
                    </div>
                    <p className="mt-2 text-sm text-gray-500">Active tokens masking sensitive data</p>
                </div>
            </div>

            {/* Encryption Traffic Chart (like Filament EncryptionTrafficWidget) */}
            <div className="fi-card p-6">
                <h3 className="text-base font-semibold leading-6 text-gray-950 mb-6">
                    Daily Crypto Traffic (Encrypt vs Decrypt)
                </h3>
                <div className="h-72 w-full">
                    {chartData.length > 0 ? (
                        <ResponsiveContainer width="100%" height="100%" minHeight={200}>
                            <AreaChart data={chartData}>
                                <CartesianGrid strokeDasharray="3 3" stroke="#e5e7eb" />
                                <XAxis dataKey="name" tick={{ fontSize: 12 }} stroke="#6b7280" />
                                <YAxis tick={{ fontSize: 12 }} stroke="#6b7280" allowDecimals={false} />
                                <Tooltip />
                                <Legend />
                                <Area type="monotone" dataKey="Encryptions" stroke="#3b82f6" fill="rgba(59,130,246,0.2)" strokeWidth={2} />
                                <Area type="monotone" dataKey="Decryptions" stroke="#10b981" fill="rgba(16,185,129,0.2)" strokeWidth={2} />
                            </AreaChart>
                        </ResponsiveContainer>
                    ) : (
                        <div className="h-full w-full bg-gray-50 rounded-lg flex items-center justify-center border border-dashed border-gray-300">
                            <span className="text-sm text-gray-500 font-medium">Loading chart data...</span>
                        </div>
                    )}
                </div>
            </div>

            {/* Recent Audit Logs (like Filament RecentAuditLogsWidget) */}
            <div className="fi-card overflow-hidden">
                <div className="px-6 py-4 border-b border-gray-200">
                    <h3 className="text-base font-semibold leading-6 text-gray-950">
                        Live Cryptographic Audit Trail
                    </h3>
                </div>
                <div className="overflow-x-auto">
                    <table className="min-w-full divide-y divide-gray-200">
                        <thead className="bg-gray-50">
                            <tr>
                                <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">Timestamp</th>
                                <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">Action</th>
                                <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">Key Used</th>
                                <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">Source IP</th>
                            </tr>
                        </thead>
                        <tbody className="bg-white divide-y divide-gray-200">
                            {recentLogs.length > 0 ? recentLogs.map((log) => (
                                <tr key={log.ID}>
                                    <td className="px-6 py-4 whitespace-nowrap text-sm text-gray-500">
                                        {new Date(log.CreatedAt).toLocaleString()}
                                    </td>
                                    <td className="px-6 py-4 whitespace-nowrap">
                                        <span className={`inline-flex items-center rounded-md px-2 py-1 text-xs font-medium ring-1 ring-inset ${actionColor(log.action)}`}>
                                            {log.action}
                                        </span>
                                    </td>
                                    <td className="px-6 py-4 whitespace-nowrap text-sm text-gray-900 font-mono">{log.key_id || '-'}</td>
                                    <td className="px-6 py-4 whitespace-nowrap text-sm text-gray-500">{log.ip_address || '-'}</td>
                                </tr>
                            )) : (
                                <tr>
                                    <td colSpan="4" className="px-6 py-8 text-center text-sm text-gray-500">
                                        No audit logs recorded yet
                                    </td>
                                </tr>
                            )}
                        </tbody>
                    </table>
                </div>
            </div>
        </div>
    );
}
