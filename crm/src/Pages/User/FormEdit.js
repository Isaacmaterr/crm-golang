import React, { useEffect, useState } from 'react';
import api from '../../Service/api';
import { useParams } from 'react-router-dom';
import {
    UserCircleIcon, StarIcon, AtSymbolIcon, MoonIcon, PowerIcon,
    ArrowPathIcon, RocketLaunchIcon, CheckCircleIcon, ExclamationTriangleIcon,
} from '@heroicons/react/24/outline';

function FormEdit() {
    const params = useParams();
    const [formData, setFormData] = useState({
        nick: '',
        username: '',
        activated: 0
    });

    const [loading, setLoading] = useState(false);
    const [message, setMessage] = useState('');
    useEffect(() => {

        async function fetchData() {
            const response = await api.get('/logado/user/get/' + params.id);
            setFormData({
                nick: response.data.user.nick,
                username: response.data.user.username,
                activated: response.data.user.activated
            });
        }
        fetchData();
    }, [params.id]);
    // Função para atualizar os campos do formulário
    const handleChange = (e) => {
        const { name, value, type, checked } = e.target;

        // Correção: garantir que o valor seja number 0 ou 1
        if (type === 'checkbox') {
            setFormData(prevState => ({
                ...prevState,
                [name]: checked ? 1 : 0
            }));
        } else {
            setFormData(prevState => ({
                ...prevState,
                [name]: value
            }));
        }
    };

    // Função para enviar os dados para a API
    const handleSubmit = async (e) => {
        e.preventDefault();
        setLoading(true);
        setMessage('');

        try {
            console.log('Enviando dados:', formData);

            const response = await api.post('/logado/user/updated/' + params.id, formData);
            console.log('Resposta da API:', response);
            if (response.data.ok) {
                setMessage('Cadastro realizado com sucesso!');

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
        console.log(formData),
        <>

            {formData.nick === '' ? <p>Carregando...</p> : (
                <form onSubmit={handleSubmit} className="space-y-6">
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
                                placeholder={formData.nick}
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
                                disabled
                                className="w-full px-4 py-3 bg-gray-800/50 border border-purple-500/30 rounded-lg text-white placeholder-gray-500 focus:outline-none focus:ring-2 focus:ring-purple-500 focus:border-transparent transition-all duration-300"
                                placeholder={formData.username}
                            />
                            <div className="absolute inset-y-0 right-0 flex items-center pr-3">
                                <MoonIcon className="size-3.5 text-purple-400" />
                            </div>
                        </div>
                    </div>
                    <div className="flex items-center justify-between p-4 bg-gray-800/30 rounded-lg border border-purple-500/20">
                        <div className="flex items-center space-x-3">
                            <PowerIcon className={`size-5 ${formData.activated === 1 ? 'text-green-400' : 'text-gray-500'}`} />
                            <div>
                                <span className="font-medium text-gray-300">Conta ativa</span>
                                <p className="text-sm text-gray-500">Usuário poderá acessar imediatamente</p>
                            </div>
                        </div>

                        <label className="relative inline-flex items-center cursor-pointer">
                            <input
                                type="checkbox"
                                name="activated"
                                checked={formData.activated === 1}
                                onChange={handleChange}
                                className="sr-only peer"
                            />
                            <div className="w-12 h-6 bg-gray-700 peer-focus:outline-none rounded-full peer peer-checked:after:translate-x-6 peer-checked:after:border-white after:content-[''] after:absolute after:top-[2px] after:left-[2px] after:bg-white after:border-gray-300 after:border after:rounded-full after:h-5 after:w-5 after:transition-all peer-checked:bg-green-600"></div>
                        </label>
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
                                Atualizando...
                            </div>
                        ) : (
                            <div className="flex items-center justify-center">
                                <RocketLaunchIcon className="size-4 mr-2" />
                                Atualizar Usuário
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

            )
            }
        </>
    );
}

export default FormEdit;