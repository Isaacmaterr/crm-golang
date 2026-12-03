import React, { useState } from 'react';
import api from '../../Service/api';
import {
    UserCircleIcon, StarIcon, AtSymbolIcon, MoonIcon, LockClosedIcon, KeyIcon,
    ArrowPathIcon, RocketLaunchIcon, CheckCircleIcon, ExclamationTriangleIcon,
} from '@heroicons/react/24/outline';

function Form() {
    const [formData, setFormData] = useState({
        nick: '',
        username: '',
        password: ''
    });

    const [loading, setLoading] = useState(false);
    const [message, setMessage] = useState('');

    // Função para atualizar os campos do formulário
    const handleChange = (e) => {
        const { name, value } = e.target;
        setFormData(prevState => ({
            ...prevState,
            [name]: value
        }));
    };

    // Função para enviar os dados para a API
    const handleSubmit = async (e) => {
        e.preventDefault();
        setLoading(true);
        setMessage('');

        try {
            console.log('Enviando dados:', formData);

            const response = await api.post('/logado/user/created', formData);
            console.log('Resposta da API:', response);
            if (response.data.ok) {
                setMessage('Cadastro realizado com sucesso!');
                setFormData({
                    nick: '',
                    username: '',
                    password: ''
                });
            } else {
                setMessage('Erro ao cadastrar. Tente novamente.');
            }
        } catch (error) {
            setMessage('Erro de conexão. Verifique sua internet.');
            console.error('Erro:', error);
        } finally {
            setLoading(false);
        }
    };

    return (
        <>
            <form onSubmit={handleSubmit} className="space-y-6">
                {/* Campo Nick */}
                <div className="space-y-2">
                    <label className="flex items-center text-sm font-medium text-gray-300">
                        <UserCircleIcon className="size-4 mr-2 text-purple-400" />
                        Nome Completo
                    </label>
                    <div className="relative">
                        <input
                            type="text"
                            name="nick"
                            value={formData.nick}
                            onChange={handleChange}
                            required
                            className="w-full px-4 py-3 bg-gray-800/50 border border-purple-500/30 rounded-lg text-white placeholder-gray-500 focus:outline-none focus:ring-2 focus:ring-purple-500 focus:border-transparent transition-all duration-300"
                            placeholder="Ex: Maria Santos"
                        />
                        <div className="absolute inset-y-0 right-0 flex items-center pr-3">
                            <StarIcon className="size-3.5 text-purple-400" />
                        </div>
                    </div>
                </div>

                {/* Campo Username */}
                <div className="space-y-2">
                    <label className="flex items-center text-sm font-medium text-gray-300">
                        <AtSymbolIcon className="size-4 mr-2 text-purple-400" />
                        Username
                    </label>
                    <div className="relative">
                        <input
                            type="text"
                            name="username"
                            value={formData.username}
                            onChange={handleChange}
                            required
                            className="w-full px-4 py-3 bg-gray-800/50 border border-purple-500/30 rounded-lg text-white placeholder-gray-500 focus:outline-none focus:ring-2 focus:ring-purple-500 focus:border-transparent transition-all duration-300"
                            placeholder="Ex: marias123"
                        />
                        <div className="absolute inset-y-0 right-0 flex items-center pr-3">
                            <MoonIcon className="size-3.5 text-purple-400" />
                        </div>
                    </div>
                </div>

                {/* Campo Password */}
                <div className="space-y-2">
                    <label className="flex items-center text-sm font-medium text-gray-300">
                        <LockClosedIcon className="size-4 mr-2 text-purple-400" />
                        Senha
                    </label>
                    <div className="relative">
                        <input
                            type="password"
                            name="password"
                            value={formData.password}
                            onChange={handleChange}
                            required
                            className="w-full px-4 py-3 bg-gray-800/50 border border-purple-500/30 rounded-lg text-white placeholder-gray-500 focus:outline-none focus:ring-2 focus:ring-purple-500 focus:border-transparent transition-all duration-300"
                            placeholder="Digite sua senha"
                        />
                        <div className="absolute inset-y-0 right-0 flex items-center pr-3">
                            <KeyIcon className="size-3.5 text-purple-400" />
                        </div>
                    </div>
                </div>

                {/* Botão de Submit */}
                <button
                    type="submit"
                    disabled={loading}
                    className="w-full py-3 px-4 bg-gradient-to-r from-purple-600 to-pink-600 hover:from-purple-700 hover:to-pink-700 text-white font-semibold rounded-lg shadow-lg transition-all duration-300 transform hover:scale-105 focus:outline-none focus:ring-2 focus:ring-purple-500 focus:ring-offset-2 focus:ring-offset-gray-900 disabled:opacity-50 disabled:cursor-not-allowed"
                >
                    {loading ? (
                        <div className="flex items-center justify-center">
                            <ArrowPathIcon className="size-4 mr-2 animate-spin" />
                            Cadastrando...
                        </div>
                    ) : (
                        <div className="flex items-center justify-center">
                            <RocketLaunchIcon className="size-4 mr-2" />
                            Cadastrar Usuário
                        </div>
                    )}
                </button>

                {/* Mensagem de feedback */}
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
        </>
    );
}

export default Form;