import React, { useState, useEffect } from 'react';
import api from '../utils/api';

export default function AuditLogsPage() {
    const [logs, setLogs] = useState([]);

    useEffect(() => {
        async function fetchLogs() {
            try {
                const res = await api.get('/audit-logs');
                setLogs(res.data.data || []);
            } catch (err) {
                console.error("Failed to fetch audit logs");
            }
        }
        fetchLogs();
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

    return (
        <div>
            <div className="fi-card overflow-hidden">
                <div className="overflow-x-auto">
                    <table className="min-w-full divide-y divide-gray-200">
                        <thead className="bg-gray-50">
                            <tr>
                                <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">Timestamp</th>
                                <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">User ID</th>
                                <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">Action</th>
                                <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">Key ID</th>
                                <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">IP Address</th>
                            </tr>
                        </thead>
                        <tbody className="bg-white divide-y divide-gray-200">
                            {logs.length > 0 ? logs.map((log) => (
                                <tr key={log.ID} className="hover:bg-gray-50">
                                    <td className="px-6 py-4 whitespace-nowrap text-sm text-gray-500">
                                        {new Date(log.CreatedAt).toLocaleString()}
                                    </td>
                                    <td className="px-6 py-4 whitespace-nowrap text-sm text-gray-900">{log.user_id || '-'}</td>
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
                                    <td colSpan="5" className="px-6 py-8 text-center text-sm text-gray-500">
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
