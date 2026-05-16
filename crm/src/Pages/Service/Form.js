import React, { useState } from 'react';
import api from '../../Service/api';

const CATEGORIES = ['Hair', 'Skin', 'Nail', 'Makeup', 'Other'];

function ServiceForm() {
    const [formData, setFormData] = useState({
        name: '',
        category: '',
        base_price: '',
        duration_minutes: '',
        description: '',
        active: true,
    });
    const [loading, setLoading] = useState(false);
    const [message, setMessage] = useState('');

    const handleChange = (e) => {
        const { name, value, type, checked } = e.target;
        setFormData(prev => ({ ...prev, [name]: type === 'checkbox' ? checked : value }));
    };

    const handleSubmit = async (e) => {
        e.preventDefault();
        setLoading(true);
        setMessage('');
        try {
            const payload = {
                ...formData,
                base_price: parseFloat(formData.base_price) || 0,
                duration_minutes: parseInt(formData.duration_minutes) || 0,
            };
            const response = await api.post('/logado/service/created', payload);
            if (response.data.ok) {
                setMessage('Serviço cadastrado com sucesso!');
                setFormData({ name: '', category: '', base_price: '', duration_minutes: '', description: '', active: true });
            } else {
                setMessage('Erro ao cadastrar. Tente novamente.');
            }
        } catch (error) {
            setMessage('Erro de conexão. Verifique sua internet.');
        } finally {
            setLoading(false);
        }
    };

    const inputClass = "w-full px-4 py-3 bg-gray-800/50 border border-purple-500/30 rounded-lg text-white placeholder-gray-500 focus:outline-none focus:ring-2 focus:ring-purple-500 focus:border-transparent transition-all duration-300";
    const labelClass = "flex items-center text-sm font-medium text-gray-300";

    return (
        <form onSubmit={handleSubmit} className="space-y-6">
            <div className="grid grid-cols-1 md:grid-cols-2 gap-6">
                <div className="space-y-2">
                    <label className={labelClass}>
                        <i className="fas fa-concierge-bell mr-2 text-purple-400"></i>
                        Nome *
                    </label>
                    <input type="text" name="name" value={formData.name} onChange={handleChange} required className={inputClass} placeholder="Ex: Corte Feminino" />
                </div>

                <div className="space-y-2">
                    <label className={labelClass}>
                        <i className="fas fa-tags mr-2 text-purple-400"></i>
                        Categoria *
                    </label>
                    <select name="category" value={formData.category} onChange={handleChange} required className={inputClass}>
                        <option value="">Selecione...</option>
                        {CATEGORIES.map(c => <option key={c} value={c}>{c}</option>)}
                    </select>
                </div>

                <div className="space-y-2">
                    <label className={labelClass}>
                        <i className="fas fa-dollar-sign mr-2 text-purple-400"></i>
                        Preço Base *
                    </label>
                    <input type="number" step="0.01" name="base_price" value={formData.base_price} onChange={handleChange} required className={inputClass} placeholder="0.00" />
                </div>

                <div className="space-y-2">
                    <label className={labelClass}>
                        <i className="fas fa-clock mr-2 text-purple-400"></i>
                        Duração (minutos) *
                    </label>
                    <input type="number" name="duration_minutes" value={formData.duration_minutes} onChange={handleChange} required min={1} className={inputClass} placeholder="Ex: 60" />
                </div>
            </div>

            <div className="space-y-2">
                <label className={labelClass}>
                    <i className="fas fa-align-left mr-2 text-purple-400"></i>
                    Descrição
                </label>
                <textarea name="description" value={formData.description} onChange={handleChange} rows={3} className={inputClass} placeholder="Descrição do serviço..." />
            </div>

            <div className="flex items-center justify-between p-4 bg-gray-800/30 rounded-lg border border-purple-500/20">
                <div className="flex items-center space-x-3">
                    <i className={`fas fa-power-off text-lg ${formData.active ? 'text-green-400' : 'text-gray-500'}`}></i>
                    <span className="font-medium text-gray-300">Serviço ativo</span>
                </div>
                <label className="relative inline-flex items-center cursor-pointer">
                    <input type="checkbox" name="active" checked={formData.active} onChange={handleChange} className="sr-only peer" />
                    <div className="w-12 h-6 bg-gray-700 peer-focus:outline-none rounded-full peer peer-checked:after:translate-x-6 peer-checked:after:border-white after:content-[''] after:absolute after:top-[2px] after:left-[2px] after:bg-white after:border-gray-300 after:border after:rounded-full after:h-5 after:w-5 after:transition-all peer-checked:bg-green-600"></div>
                </label>
            </div>

            <button type="submit" disabled={loading} className="w-full py-3 px-4 bg-gradient-to-r from-purple-600 to-pink-600 hover:from-purple-700 hover:to-pink-700 text-white font-semibold rounded-lg shadow-lg transition-all duration-300 transform hover:scale-105 focus:outline-none focus:ring-2 focus:ring-purple-500 focus:ring-offset-2 focus:ring-offset-gray-900 disabled:opacity-50 disabled:cursor-not-allowed">
                {loading ? (
                    <div className="flex items-center justify-center"><i className="fas fa-spinner fa-spin mr-2"></i>Cadastrando...</div>
                ) : (
                    <div className="flex items-center justify-center"><i className="fas fa-rocket mr-2"></i>Cadastrar Serviço</div>
                )}
            </button>

            {message && (
                <div className={`p-4 rounded-lg border ${message.includes('sucesso') ? 'bg-green-900/30 border-green-500 text-green-400' : 'bg-red-900/30 border-red-500 text-red-400'}`}>
                    <div className="flex items-center">
                        <i className={`fas ${message.includes('sucesso') ? 'fa-check-circle' : 'fa-exclamation-triangle'} mr-2`}></i>
                        {message}
                    </div>
                </div>
            )}
        </form>
    );
}

export default ServiceForm;
