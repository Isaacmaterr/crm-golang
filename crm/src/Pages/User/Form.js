import React, { useState } from 'react';
import api from '../../Service/api';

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
                        <i className="fas fa-user-circle mr-2 text-purple-400"></i>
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
                            <i className="fas fa-star text-purple-400 text-xs"></i>
                        </div>
                    </div>
                </div>

                {/* Campo Username */}
                <div className="space-y-2">
                    <label className="flex items-center text-sm font-medium text-gray-300">
                        <i className="fas fa-at mr-2 text-purple-400"></i>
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
                            <i className="fas fa-moon text-purple-400 text-xs"></i>
                        </div>
                    </div>
                </div>

                {/* Campo Password */}
                <div className="space-y-2">
                    <label className="flex items-center text-sm font-medium text-gray-300">
                        <i className="fas fa-lock mr-2 text-purple-400"></i>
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
                            <i className="fas fa-key text-purple-400 text-xs"></i>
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
                            <i className="fas fa-spinner fa-spin mr-2"></i>
                            Cadastrando...
                        </div>
                    ) : (
                        <div className="flex items-center justify-center">
                            <i className="fas fa-rocket mr-2"></i>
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
                            <i className={`fas ${message.includes('sucesso') ? 'fa-check-circle' : 'fa-exclamation-triangle'
                                } mr-2`}></i>
                            {message}
                        </div>
                    </div>
                )}
            </form>
        </>
    );
}

export default Form;