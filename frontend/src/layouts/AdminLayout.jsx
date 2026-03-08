import React from 'react';
import { Navigate, Outlet, Link, useNavigate, useLocation } from 'react-router-dom';
import { Shield, Home, Users, Activity, LogOut, Search, Menu, Bell, Key } from 'lucide-react';

export default function AdminLayout() {
    const token = localStorage.getItem('token');
    const user = JSON.parse(localStorage.getItem('user') || '{}');
    const navigate = useNavigate();
    const location = useLocation();

    if (!token) {
        return <Navigate to="/login" replace />;
    }

    const handleLogout = () => {
        localStorage.removeItem('token');
        localStorage.removeItem('user');
        navigate('/login');
    };

    const isActive = (path) => {
        if (path === '/' && location.pathname === '/') return true;
        if (path !== '/' && location.pathname.startsWith(path)) return true;
        return false;
    };

    return (
        <div className="min-h-screen flex text-gray-950 bg-gray-50">
            {/* Sidebar (Filament Style) */}
            <aside className="w-72 fi-sidebar shrink-0 flex flex-col hidden lg:flex">
                {/* Logo Area */}
                <div className="h-16 flex items-center px-6">
                    <div className="font-bold text-xl tracking-tight text-gray-950 flex items-center">
                        <Shield className="h-6 w-6 text-indigo-600 mr-2" />
                        EnkripsiKey KMS
                    </div>
                </div>

                {/* Navigation Links */}
                <nav className="flex-1 px-4 py-4 space-y-1 overflow-y-auto">
                    <Link to="/" className={`flex items-center px-3 py-2 text-sm font-medium rounded-lg transition-colors focus:outline-none focus:ring-2 focus:ring-indigo-500 ${isActive('/') ? 'bg-gray-100 text-indigo-600' : 'text-gray-700 hover:bg-gray-50 hover:text-gray-950'}`}>
                        <Home className={`h-5 w-5 mr-3 flex-shrink-0 ${isActive('/') ? 'text-indigo-600' : 'text-gray-400 group-hover:text-gray-500'}`} />
                        Dashboard
                    </Link>
                    <Link to="/users" className={`flex items-center px-3 py-2 text-sm font-medium rounded-lg transition-colors focus:outline-none focus:ring-2 focus:ring-indigo-500 ${isActive('/users') ? 'bg-gray-100 text-indigo-600' : 'text-gray-700 hover:bg-gray-50 hover:text-gray-950'}`}>
                        <Users className={`h-5 w-5 mr-3 flex-shrink-0 ${isActive('/users') ? 'text-indigo-600' : 'text-gray-400 group-hover:text-gray-500'}`} />
                        Users
                    </Link>
                    <Link to="/keys" className={`flex items-center px-3 py-2 text-sm font-medium rounded-lg transition-colors focus:outline-none focus:ring-2 focus:ring-indigo-500 ${isActive('/keys') ? 'bg-gray-100 text-indigo-600' : 'text-gray-700 hover:bg-gray-50 hover:text-gray-950'}`}>
                        <Key className={`h-5 w-5 mr-3 flex-shrink-0 ${isActive('/keys') ? 'text-indigo-600' : 'text-gray-400 group-hover:text-gray-500'}`} />
                        Key Management
                    </Link>
                    <Link to="/audit" className={`flex items-center px-3 py-2 text-sm font-medium rounded-lg transition-colors focus:outline-none focus:ring-2 focus:ring-indigo-500 ${isActive('/audit') ? 'bg-gray-100 text-indigo-600' : 'text-gray-700 hover:bg-gray-50 hover:text-gray-950'}`}>
                        <Activity className={`h-5 w-5 mr-3 flex-shrink-0 ${isActive('/audit') ? 'text-indigo-600' : 'text-gray-400 group-hover:text-gray-500'}`} />
                        Audit Logs
                    </Link>
                </nav>
            </aside>

            {/* Main Content Area */}
            <div className="flex-1 flex flex-col h-screen overflow-hidden">
                {/* Topbar (Filament Style) */}
                <header className="fi-topbar h-16 flex items-center justify-between px-4 sm:px-6 lg:px-8">
                    <div className="flex items-center">
                        <button type="button" className="lg:hidden -ml-2 p-2 rounded-md text-gray-400 hover:text-gray-500 hover:bg-gray-100 focus:outline-none focus:ring-2 focus:ring-inset focus:ring-indigo-500">
                            <span className="sr-only">Open sidebar</span>
                            <Menu className="h-6 w-6" aria-hidden="true" />
                        </button>

                        {/* Global Search Placeholder */}
                        <div className="hidden lg:flex flex-1 items-center ml-4">
                            <div className="w-96 max-w-lg relative">
                                <label htmlFor="search" className="sr-only">Search</label>
                                <div className="relative">
                                    <div className="pointer-events-none absolute inset-y-0 left-0 flex items-center pl-3">
                                        <Search className="h-5 w-5 text-gray-400" aria-hidden="true" />
                                    </div>
                                    <input id="search" name="search" className="block w-full rounded-lg border-0 bg-white py-1.5 pl-10 pr-3 text-gray-900 ring-1 ring-inset ring-gray-300 placeholder:text-gray-400 focus:ring-2 focus:ring-inset focus:ring-indigo-600 sm:text-sm sm:leading-6" placeholder="Search" type="search" />
                                </div>
                            </div>
                        </div>
                    </div>

                    <div className="flex items-center space-x-4">
                        {/* Notifications */}
                        <button type="button" className="rounded-full bg-white p-1 text-gray-400 hover:text-gray-500 focus:outline-none focus:ring-2 focus:ring-indigo-500 focus:ring-offset-2">
                            <span className="sr-only">View notifications</span>
                            <Bell className="h-6 w-6" aria-hidden="true" />
                        </button>

                        {/* Profile dropdown */}
                        <div className="relative flex items-center space-x-3 ml-3 border-l border-gray-200 pl-4">
                            <div className="flex flex-col items-end">
                                <span className="text-sm font-semibold text-gray-900">{user.name || 'Administrator'}</span>
                            </div>
                            <button onClick={handleLogout} className="text-gray-500 hover:text-gray-700 hover:bg-gray-100 p-2 rounded-full transition-colors" title="Sign out">
                                <LogOut className="h-5 w-5" />
                            </button>
                        </div>
                    </div>
                </header>

                {/* Main Page Content */}
                <main className="fi-main overflow-y-auto">
                    <div className="px-4 sm:px-6 lg:px-8 py-8 w-full max-w-7xl mx-auto">
                        {/* Page Header */}
                        <div className="mb-8 flex items-center justify-between">
                            <h1 className="text-2xl font-bold tracking-tight text-gray-950">
                                {location.pathname === '/' ? 'Dashboard' : location.pathname.substring(1).charAt(0).toUpperCase() + location.pathname.substring(2)}
                            </h1>
                        </div>

                        <Outlet />
                    </div>
                </main>
            </div>
        </div>
    );
}
