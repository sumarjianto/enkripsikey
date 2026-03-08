import React, { useState, useEffect } from 'react';
import api from '../utils/api';
import { Key, Plus, RefreshCw, X, CheckCircle, XCircle, Download, UploadCloud } from 'lucide-react';

export default function KeyManagementPage() {
    const [keys, setKeys] = useState([]);
    const [showCreateModal, setShowCreateModal] = useState(false);
    const [showRotateModal, setShowRotateModal] = useState(false);
    const [showRestoreModal, setShowRestoreModal] = useState(false);
    const [createForm, setCreateForm] = useState({ key_name: '' });
    const [rotateForm, setRotateForm] = useState({ key_name: '' });

    // Restore state
    const [restoreType, setRestoreType] = useState('single'); // 'single' or 'bulk'
    const [restoreForm, setRestoreForm] = useState({ key_name: '', backup: '' });
    const [bulkRestoreFile, setBulkRestoreFile] = useState(null);

    const [notification, setNotification] = useState(null);

    const fetchKeys = async () => {
        try {
            const res = await api.get('/keys');
            setKeys(res.data.data || []);
        } catch (err) {
            console.error("Failed to fetch keys");
        }
    };

    useEffect(() => { fetchKeys(); }, []);

    const showNotif = (type, title, body) => {
        setNotification({ type, title, body });
        setTimeout(() => setNotification(null), 4000);
    };

    const handleCreate = async (e) => {
        e.preventDefault();
        try {
            await api.post('/keys/create', createForm);
            showNotif('success', 'Key Provisioned Successfully', `The key '${createForm.key_name}' is now available for cryptographic operations.`);
            setCreateForm({ key_name: '' });
            setShowCreateModal(false);
            fetchKeys();
        } catch (err) {
            showNotif('error', 'Failed to provision key', err.response?.data?.error || err.message);
        }
    };

    const handleRotate = async (e) => {
        e.preventDefault();
        try {
            await api.post('/keys/rotate', rotateForm);
            showNotif('success', 'Key Rotated Successfully', `A new version for '${rotateForm.key_name}' has been generated.`);
            setRotateForm({ key_name: '' });
            setShowRotateModal(false);
            fetchKeys();
        } catch (err) {
            showNotif('error', 'Failed to rotate key', err.response?.data?.error || err.message);
        }
    };

    const handleBackup = async (keyName) => {
        try {
            const res = await api.get(`/keys/backup/${keyName}`);
            const backupStr = res.data.data;

            // Trigger download file
            const element = document.createElement("a");
            const file = new Blob([backupStr], { type: 'text/plain' });
            element.href = URL.createObjectURL(file);
            element.download = `${keyName}-backup.vault`;
            document.body.appendChild(element);
            element.click();
            document.body.removeChild(element);

            showNotif('success', 'Backup Downloaded', `The backup file for '${keyName}' has been securely downloaded.`);
        } catch (err) {
            showNotif('error', 'Failed to backup key', err.response?.data?.error || err.message);
        }
    };

    const handleBulkBackup = async () => {
        try {
            const res = await api.get('/keys/backup-all');
            const backups = res.data.data;

            if (!backups || backups.length === 0) {
                showNotif('error', 'No Keys Backed Up', 'There are no keys available or exportable to backup.');
                return;
            }

            // Download JSON file
            const element = document.createElement("a");
            const file = new Blob([JSON.stringify(backups, null, 2)], { type: 'application/json' });
            element.href = URL.createObjectURL(file);
            element.download = `all-keys-backup-${new Date().toISOString().slice(0, 10)}.json`;
            document.body.appendChild(element);
            element.click();
            document.body.removeChild(element);

            showNotif('success', 'Bulk Backup Downloaded', `Successfully backed up ${backups.length} keys.`);
        } catch (err) {
            showNotif('error', 'Failed to bulk backup keys', err.response?.data?.error || err.message);
        }
    };

    const handleRestore = async (e) => {
        e.preventDefault();

        try {
            if (restoreType === 'single') {
                await api.post('/keys/restore', restoreForm);
                showNotif('success', 'Key Restored Successfully', `The key '${restoreForm.key_name}' has been restored.`);
            } else if (restoreType === 'bulk') {
                if (!bulkRestoreFile) {
                    showNotif('error', 'File Required', 'Please select a JSON backup file first.');
                    return;
                }

                // Read and parse file
                const reader = new FileReader();
                reader.onload = async (event) => {
                    try {
                        const fileContent = event.target.result;
                        const jsonData = JSON.parse(fileContent);

                        if (!Array.isArray(jsonData)) {
                            showNotif('error', 'Invalid Format', 'Backup file must contain a JSON array of keys.');
                            return;
                        }

                        const res = await api.post('/keys/restore-bulk', { keys: jsonData });
                        const { restored, skipped } = res.data.data;

                        showNotif('success', 'Bulk Restore Complete', `Restored ${restored} keys. Skipped ${skipped} existing keys.`);
                        setShowRestoreModal(false);
                        setBulkRestoreFile(null);
                        fetchKeys();
                    } catch (parseErr) {
                        showNotif('error', 'Invalid File', 'Failed to parse the JSON backup file.');
                    }
                };
                reader.readAsText(bulkRestoreFile);
                return; // Return early, let onload callback finish the execution
            }

            setRestoreForm({ key_name: '', backup: '' });
            setShowRestoreModal(false);
            fetchKeys();
        } catch (err) {
            showNotif('error', 'Restore Failed', err.response?.data?.error || err.message);
        }
    };

    return (
        <div>
            {/* Notification Toast */}
            {notification && (
                <div className={`fixed top-4 right-4 z-50 max-w-sm rounded-lg p-4 shadow-lg ring-1 ring-inset transition-all ${notification.type === 'success'
                    ? 'bg-green-50 text-green-800 ring-green-600/20'
                    : 'bg-red-50 text-red-800 ring-red-600/20'
                    }`}>
                    <div className="flex items-start gap-3">
                        {notification.type === 'success'
                            ? <CheckCircle className="h-5 w-5 text-green-600 mt-0.5 shrink-0" />
                            : <XCircle className="h-5 w-5 text-red-600 mt-0.5 shrink-0" />
                        }
                        <div>
                            <p className="text-sm font-semibold">{notification.title}</p>
                            <p className="mt-1 text-xs">{notification.body}</p>
                        </div>
                        <button onClick={() => setNotification(null)} className="ml-auto text-gray-400 hover:text-gray-600">
                            <X className="h-4 w-4" />
                        </button>
                    </div>
                </div>
            )}

            {/* Header with Action Buttons */}
            <div className="flex items-center justify-between mb-6">
                <div />
                <div className="flex gap-3">
                    <button
                        onClick={handleBulkBackup}
                        className="inline-flex items-center rounded-lg bg-gray-600 px-4 py-2 text-sm font-semibold text-white shadow-sm hover:bg-gray-500 transition-colors"
                    >
                        <Download className="h-4 w-4 mr-2" />
                        Bulk Backup All
                    </button>
                    <button
                        onClick={() => setShowRestoreModal(true)}
                        className="inline-flex items-center rounded-lg bg-green-600 px-4 py-2 text-sm font-semibold text-white shadow-sm hover:bg-green-500 transition-colors"
                    >
                        <UploadCloud className="h-4 w-4 mr-2" />
                        Restore Key
                    </button>
                    <button
                        onClick={() => setShowRotateModal(true)}
                        className="inline-flex items-center rounded-lg bg-amber-500 px-4 py-2 text-sm font-semibold text-white shadow-sm hover:bg-amber-400 transition-colors"
                    >
                        <RefreshCw className="h-4 w-4 mr-2" />
                        Rotate Key Version
                    </button>
                    <button
                        onClick={() => setShowCreateModal(true)}
                        className="inline-flex items-center rounded-lg bg-indigo-600 px-4 py-2 text-sm font-semibold text-white shadow-sm hover:bg-indigo-500 transition-colors"
                    >
                        <Plus className="h-4 w-4 mr-2" />
                        Create New Key
                    </button>
                </div>
            </div>

            {/* Keys Table */}
            <div className="fi-card overflow-hidden">
                <div className="overflow-x-auto">
                    <table className="min-w-full divide-y divide-gray-200">
                        <thead className="bg-gray-50">
                            <tr>
                                <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider w-12"></th>
                                <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">Key Name</th>
                                <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">Backend Type</th>
                                <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">Status</th>
                                <th className="px-6 py-3 text-right text-xs font-medium text-gray-500 uppercase tracking-wider">Actions</th>
                            </tr>
                        </thead>
                        <tbody className="bg-white divide-y divide-gray-200">
                            {keys.length > 0 ? keys.map((keyName, idx) => (
                                <tr key={idx} className="hover:bg-gray-50">
                                    <td className="px-6 py-4">
                                        <Key className="h-5 w-5 text-indigo-500" />
                                    </td>
                                    <td className="px-6 py-4 whitespace-nowrap text-sm font-medium text-gray-900">{keyName}</td>
                                    <td className="px-6 py-4 whitespace-nowrap text-sm text-gray-500">Transit Engine Key</td>
                                    <td className="px-6 py-4 whitespace-nowrap">
                                        <span className="inline-flex items-center rounded-md bg-green-50 px-2 py-1 text-xs font-medium text-green-700 ring-1 ring-inset ring-green-600/20">
                                            Active
                                        </span>
                                    </td>
                                    <td className="px-6 py-4 whitespace-nowrap text-right text-sm">
                                        <button
                                            onClick={() => handleBackup(keyName)}
                                            className="text-gray-600 hover:text-indigo-600 transition-colors p-1 rounded hover:bg-gray-100"
                                            title="Backup Key Material"
                                        >
                                            <Download className="h-4 w-4" />
                                        </button>
                                    </td>
                                </tr>
                            )) : (
                                <tr>
                                    <td colSpan="5" className="px-6 py-8 text-center text-sm text-gray-500">
                                        No keys provisioned yet
                                    </td>
                                </tr>
                            )}
                        </tbody>
                    </table>
                </div>
            </div>

            {/* Create Key Modal */}
            {showCreateModal && (
                <div className="fixed inset-0 z-50 overflow-y-auto">
                    <div className="flex min-h-full items-end justify-center p-4 text-center sm:items-center sm:p-0">
                        <div className="fixed inset-0 bg-gray-500/75 transition-opacity" onClick={() => setShowCreateModal(false)} />
                        <div className="relative transform overflow-hidden rounded-xl bg-white text-left shadow-xl transition-all sm:my-8 sm:w-full sm:max-w-lg ring-1 ring-gray-950/5">
                            <div className="flex items-center justify-between px-6 py-4 border-b border-gray-200">
                                <h3 className="text-lg font-semibold text-gray-950">Create New Key</h3>
                                <button onClick={() => setShowCreateModal(false)} className="text-gray-400 hover:text-gray-500">
                                    <X className="h-5 w-5" />
                                </button>
                            </div>
                            <form onSubmit={handleCreate}>
                                <div className="px-6 py-4 space-y-4">
                                    <div>
                                        <label className="block text-sm font-medium text-gray-700">Key Name (e.g. user-data-key)</label>
                                        <input
                                            type="text"
                                            required
                                            pattern="[a-zA-Z0-9_\-]+"
                                            value={createForm.key_name}
                                            onChange={(e) => setCreateForm({ key_name: e.target.value })}
                                            className="mt-1 block w-full rounded-lg border-0 py-1.5 text-gray-900 shadow-sm ring-1 ring-inset ring-gray-300 placeholder:text-gray-400 focus:ring-2 focus:ring-inset focus:ring-indigo-600 sm:text-sm sm:leading-6"
                                            placeholder="my-encryption-key"
                                        />
                                        <p className="mt-1 text-xs text-gray-500">This will provision a new encryption key in the Vault backend.</p>
                                    </div>
                                </div>
                                <div className="px-6 py-4 border-t border-gray-200 flex justify-end gap-3">
                                    <button type="button" onClick={() => setShowCreateModal(false)} className="rounded-lg px-4 py-2 text-sm font-semibold text-gray-700 hover:bg-gray-50 ring-1 ring-inset ring-gray-300">
                                        Cancel
                                    </button>
                                    <button type="submit" className="rounded-lg bg-indigo-600 px-4 py-2 text-sm font-semibold text-white shadow-sm hover:bg-indigo-500">
                                        Create Key
                                    </button>
                                </div>
                            </form>
                        </div>
                    </div>
                </div>
            )}

            {/* Rotate Key Modal */}
            {showRotateModal && (
                <div className="fixed inset-0 z-50 overflow-y-auto">
                    <div className="flex min-h-full items-end justify-center p-4 text-center sm:items-center sm:p-0">
                        <div className="fixed inset-0 bg-gray-500/75 transition-opacity" onClick={() => setShowRotateModal(false)} />
                        <div className="relative transform overflow-hidden rounded-xl bg-white text-left shadow-xl transition-all sm:my-8 sm:w-full sm:max-w-lg ring-1 ring-gray-950/5">
                            <div className="flex items-center justify-between px-6 py-4 border-b border-gray-200">
                                <h3 className="text-lg font-semibold text-gray-950">Rotate Key Version</h3>
                                <button onClick={() => setShowRotateModal(false)} className="text-gray-400 hover:text-gray-500">
                                    <X className="h-5 w-5" />
                                </button>
                            </div>
                            <form onSubmit={handleRotate}>
                                <div className="px-6 py-4 space-y-4">
                                    <div>
                                        <label className="block text-sm font-medium text-gray-700">Key Name to Rotate</label>
                                        <input
                                            type="text"
                                            required
                                            pattern="[a-zA-Z0-9_\-]+"
                                            value={rotateForm.key_name}
                                            onChange={(e) => setRotateForm({ key_name: e.target.value })}
                                            className="mt-1 block w-full rounded-lg border-0 py-1.5 text-gray-900 shadow-sm ring-1 ring-inset ring-gray-300 placeholder:text-gray-400 focus:ring-2 focus:ring-inset focus:ring-indigo-600 sm:text-sm sm:leading-6"
                                            placeholder="my-encryption-key"
                                        />
                                        <p className="mt-1 text-xs text-gray-500">Generate a new backing key version. Existing ciphertexts remain decryptable.</p>
                                    </div>
                                </div>
                                <div className="px-6 py-4 border-t border-gray-200 flex justify-end gap-3">
                                    <button type="button" onClick={() => setShowRotateModal(false)} className="rounded-lg px-4 py-2 text-sm font-semibold text-gray-700 hover:bg-gray-50 ring-1 ring-inset ring-gray-300">
                                        Cancel
                                    </button>
                                    <button type="submit" className="rounded-lg bg-amber-500 px-4 py-2 text-sm font-semibold text-white shadow-sm hover:bg-amber-400">
                                        Rotate Key
                                    </button>
                                </div>
                            </form>
                        </div>
                    </div>
                </div>
            )}

            {/* Restore Key Modal */}
            {showRestoreModal && (
                <div className="fixed inset-0 z-50 overflow-y-auto">
                    <div className="flex min-h-full items-end justify-center p-4 text-center sm:items-center sm:p-0">
                        <div className="fixed inset-0 bg-gray-500/75 transition-opacity" onClick={() => setShowRestoreModal(false)} />
                        <div className="relative transform overflow-hidden rounded-xl bg-white text-left shadow-xl transition-all sm:my-8 sm:w-full sm:max-w-lg ring-1 ring-gray-950/5">
                            <div className="flex items-center justify-between px-6 py-4 border-b border-gray-200">
                                <h3 className="text-lg font-semibold text-gray-950">Restore Key from Backup</h3>
                                <button onClick={() => setShowRestoreModal(false)} className="text-gray-400 hover:text-gray-500">
                                    <X className="h-5 w-5" />
                                </button>
                            </div>
                            <form onSubmit={handleRestore}>
                                <div className="px-6 py-4 space-y-4">
                                    <div className="rounded-md bg-blue-50 p-4">
                                        <div className="flex">
                                            <div className="ml-3 flex-1 md:flex md:justify-between">
                                                <p className="text-sm text-blue-700">
                                                    Restoring keys inserts them into Vault. If a key already exists, the operation will safely skip it to prevent overwriting.
                                                </p>
                                            </div>
                                        </div>
                                    </div>

                                    {/* Type Toggle */}
                                    <div className="flex rounded-md shadow-sm" role="group">
                                        <button
                                            type="button"
                                            onClick={() => setRestoreType('single')}
                                            className={`px-4 py-2 text-sm font-medium border rounded-l-lg focus:z-10 focus:ring-2 ${restoreType === 'single'
                                                ? 'bg-blue-50 text-blue-700 border-blue-200 z-10'
                                                : 'bg-white text-gray-900 border-gray-200 hover:bg-gray-50 hover:text-blue-700'
                                                }`}
                                        >
                                            Single Key Restore
                                        </button>
                                        <button
                                            type="button"
                                            onClick={() => setRestoreType('bulk')}
                                            className={`px-4 py-2 text-sm font-medium border-t border-b border-r rounded-r-lg focus:z-10 focus:ring-2 ${restoreType === 'bulk'
                                                ? 'bg-blue-50 text-blue-700 border-blue-200 z-10'
                                                : 'bg-white text-gray-900 border-gray-200 hover:bg-gray-50 hover:text-blue-700'
                                                }`}
                                        >
                                            Bulk JSON Restore
                                        </button>
                                    </div>

                                    {restoreType === 'single' ? (
                                        <>
                                            <div>
                                                <label className="block text-sm font-medium text-gray-700">Restore As (Key Name)</label>
                                                <input
                                                    type="text"
                                                    required={restoreType === 'single'}
                                                    pattern="[a-zA-Z0-9_\-]+"
                                                    value={restoreForm.key_name}
                                                    onChange={(e) => setRestoreForm({ ...restoreForm, key_name: e.target.value })}
                                                    className="mt-1 block w-full rounded-lg border-0 py-1.5 text-gray-900 shadow-sm ring-1 ring-inset ring-gray-300 placeholder:text-gray-400 focus:ring-2 focus:ring-inset focus:ring-indigo-600 sm:text-sm sm:leading-6"
                                                    placeholder="my-restored-key"
                                                />
                                            </div>
                                            <div>
                                                <label className="block text-sm font-medium text-gray-700">Base64 Backup Material</label>
                                                <textarea
                                                    required={restoreType === 'single'}
                                                    rows={4}
                                                    value={restoreForm.backup}
                                                    onChange={(e) => setRestoreForm({ ...restoreForm, backup: e.target.value })}
                                                    className="mt-1 block w-full rounded-lg border-0 py-1.5 text-gray-900 shadow-sm ring-1 ring-inset ring-gray-300 placeholder:text-gray-400 focus:ring-2 focus:ring-inset focus:ring-indigo-600 sm:text-sm sm:leading-6 font-mono text-xs"
                                                    placeholder="Paste the Base64 string from your .vault backup file..."
                                                />
                                            </div>
                                        </>
                                    ) : (
                                        <div>
                                            <label className="block text-sm font-medium text-gray-700">Upload Bulk Backup JSON File</label>
                                            <input
                                                type="file"
                                                accept=".json"
                                                required={restoreType === 'bulk'}
                                                onChange={(e) => setBulkRestoreFile(e.target.files[0])}
                                                className="mt-1 block w-full text-sm text-gray-500
                                                    file:mr-4 file:py-2 file:px-4
                                                    file:rounded-md file:border-0
                                                    file:text-sm file:font-semibold
                                                    file:bg-blue-50 file:text-blue-700
                                                    hover:file:bg-blue-100 border border-gray-300 rounded-lg p-2"
                                            />
                                            <p className="mt-1 text-xs text-gray-500">
                                                Select the <code className="bg-gray-100 px-1 rounded">all-keys-backup-*.json</code> file exported from the Bulk Backup feature.
                                            </p>
                                        </div>
                                    )}
                                </div>
                                <div className="px-6 py-4 border-t border-gray-200 flex justify-end gap-3">
                                    <button type="button" onClick={() => setShowRestoreModal(false)} className="rounded-lg px-4 py-2 text-sm font-semibold text-gray-700 hover:bg-gray-50 ring-1 ring-inset ring-gray-300">
                                        Cancel
                                    </button>
                                    <button type="submit" className="rounded-lg bg-green-600 px-4 py-2 text-sm font-semibold text-white shadow-sm hover:bg-green-500">
                                        Restore Key
                                    </button>
                                </div>
                            </form>
                        </div>
                    </div>
                </div>
            )}
        </div>
    );
}
