import React, { useEffect, useState } from 'react';
import api from '../../Service/api';
import { useParams } from 'react-router-dom';
import { UserIcon, EnvelopeIcon, PhoneIcon, ArrowPathIcon, RocketLaunchIcon, CheckCircleIcon, ExclamationTriangleIcon } from '@heroicons/react/24/outline';

function ClientFormEdit() {
    const params = useParams();
    const [formData, setFormData] = useState({ name: '', email: '', phone: '' });
    const [loading, setLoading] = useState(false);
    const [message, setMessage] = useState('');

    useEffect(() => {
        async function fetchData() {
            const response = await api.get('/logado/client/get/' + params.id);
            const c = response.data.client;
            setFormData({ name: c.name, email: c.email, phone: c.phone });
        }
        fetchData();
    }, [params.id]);

    const handleChange = (e) => {
        const { name, value } = e.target;
        setFormData(prev => ({ ...prev, [name]: value }));
    };

    const handleSubmit = async (e) => {
        e.preventDefault();
        setLoading(true);
        setMessage('');
        try {
            const response = await api.post('/logado/client/updated/' + params.id, formData);
            if (response.data.ok) {
                setMessage('Cliente atualizado com sucesso!');
            } else {
                setMessage('Erro ao atualizar. Tente novamente.');
            }
        } catch (error) {
            setMessage('Erro de conexão. Verifique sua internet.');
        } finally {
            setLoading(false);
        }
    };

    if (!formData.name) return <p className="text-gray-400">Carregando...</p>;

    return (
        <form onSubmit={handleSubmit} className="space-y-6">
            <div className="space-y-2">
                <label className="flex items-center text-sm font-medium text-gray-300">
                    <UserIcon className="size-4 mr-2 text-purple-400" />
                    Nome
                </label>
                <input
                    type="text"
                    name="name"
                    value={formData.name}
                    onChange={handleChange}
                    required
                    className="w-full px-4 py-3 bg-gray-800/50 border border-purple-500/30 rounded-lg text-white placeholder-gray-500 focus:outline-none focus:ring-2 focus:ring-purple-500 focus:border-transparent transition-all duration-300"
                />
            </div>

            <div className="space-y-2">
                <label className="flex items-center text-sm font-medium text-gray-300">
                    <EnvelopeIcon className="size-4 mr-2 text-purple-400" />
                    Email
                </label>
                <input
                    type="email"
                    name="email"
                    value={formData.email}
                    onChange={handleChange}
                    className="w-full px-4 py-3 bg-gray-800/50 border border-purple-500/30 rounded-lg text-white placeholder-gray-500 focus:outline-none focus:ring-2 focus:ring-purple-500 focus:border-transparent transition-all duration-300"
                />
            </div>

            <div className="space-y-2">
                <label className="flex items-center text-sm font-medium text-gray-300">
                    <PhoneIcon className="size-4 mr-2 text-purple-400" />
                    Telefone
                </label>
                <input
                    type="text"
                    name="phone"
                    value={formData.phone}
                    onChange={handleChange}
                    className="w-full px-4 py-3 bg-gray-800/50 border border-purple-500/30 rounded-lg text-white placeholder-gray-500 focus:outline-none focus:ring-2 focus:ring-purple-500 focus:border-transparent transition-all duration-300"
                />
            </div>

            <button
                type="submit"
                disabled={loading}
                className="w-full py-3 px-4 bg-gradient-to-r from-purple-600 to-pink-600 hover:from-purple-700 hover:to-pink-700 text-white font-semibold rounded-lg shadow-lg transition-all duration-300 transform hover:scale-105 focus:outline-none focus:ring-2 focus:ring-purple-500 focus:ring-offset-2 focus:ring-offset-gray-900 disabled:opacity-50 disabled:cursor-not-allowed"
            >
                {loading ? (
                    <div className="flex items-center justify-center">
                        <ArrowPathIcon className="size-4 mr-2 animate-spin" />
                        Atualizando...
                    </div>
                ) : (
                    <div className="flex items-center justify-center">
                        <RocketLaunchIcon className="size-4 mr-2" />
                        Atualizar Cliente
                    </div>
                )}
            </button>

            {message && (
                <div className={`p-4 rounded-lg border ${message.includes('sucesso')
                    ? 'bg-green-900/30 border-green-500 text-green-400'
                    : 'bg-red-900/30 border-red-500 text-red-400'
                    }`}>
                    <div className="flex items-center">
                        {message.includes('sucesso')
                            ? <CheckCircleIcon className="size-4 mr-2 shrink-0" />
                            : <ExclamationTriangleIcon className="size-4 mr-2 shrink-0" />}
                        {message}
                    </div>
                </div>
            )}
        </form>
    );
}

export default ClientFormEdit;
