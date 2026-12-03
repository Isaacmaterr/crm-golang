import React, { useEffect, useState } from 'react';
import { useParams, useNavigate } from 'react-router-dom';
import api from '../../Service/api';
import {
    Bars3BottomLeftIcon, TagIcon, CurrencyDollarIcon, CalendarIcon, CreditCardIcon,
    FlagIcon, CalendarDaysIcon, DocumentTextIcon, ArrowPathIcon, RocketLaunchIcon,
    CheckCircleIcon, ExclamationTriangleIcon,
} from '@heroicons/react/24/outline';

const CATEGORIES = [
    { value: 'fixed', label: 'Fixo' },
    { value: 'variable', label: 'Variável' },
    { value: 'other', label: 'Outro' },
];

const STATUSES = [
    { value: 'pending', label: 'Pendente' },
    { value: 'paid', label: 'Pago' },
    { value: 'cancelled', label: 'Cancelado' },
];

const PAYMENT_METHODS = ['Dinheiro', 'Cartão de Crédito', 'Cartão de Débito', 'PIX', 'Boleto', 'Transferência'];

function CostFormEdit() {
    const params = useParams();
    const navigate = useNavigate();
    const [formData, setFormData] = useState(null);
    const [loading, setLoading] = useState(false);
    const [message, setMessage] = useState('');

    useEffect(() => {
        async function fetchData() {
            const response = await api.get('/logado/cost/get/' + params.id);
            const c = response.data.cost;
            setFormData({
                description: c.description || '',
                category: c.category || '',
                amount: c.amount || '',
                payment_method: c.payment_method || '',
                due_date: c.due_date ? c.due_date.substring(0, 10) : '',
                paid_at: c.paid_at ? c.paid_at.substring(0, 10) : '',
                status: c.status || 'pending',
                recurring: c.recurring || false,
                notes: c.notes || '',
            });
        }
        fetchData();
    }, [params.id]);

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
                amount: parseFloat(formData.amount) || 0,
            };
            const response = await api.post('/logado/cost/updated/' + params.id, payload);
            if (response.data.ok) {
                setMessage('Custo atualizado com sucesso!');
                setTimeout(() => navigate('/dashboard/custos'), 800);
            } else {
                setMessage('Erro ao atualizar. Tente novamente.');
            }
        } catch (error) {
            setMessage('Erro de conexão. Verifique sua internet.');
        } finally {
            setLoading(false);
        }
    };

    if (!formData) return <p className="text-gray-400">Carregando...</p>;

    const inputClass = "w-full px-4 py-3 bg-gray-800/50 border border-purple-500/30 rounded-lg text-white placeholder-gray-500 focus:outline-none focus:ring-2 focus:ring-purple-500 focus:border-transparent transition-all duration-300";
    const labelClass = "flex items-center text-sm font-medium text-gray-300";

    return (
        <form onSubmit={handleSubmit} className="space-y-6">
            <div className="grid grid-cols-1 md:grid-cols-2 gap-6">
                <div className="space-y-2 md:col-span-2">
                    <label className={labelClass}><Bars3BottomLeftIcon className="size-4 mr-2 text-purple-400" />Descrição *</label>
                    <input type="text" name="description" value={formData.description} onChange={handleChange} required className={inputClass} />
                </div>

                <div className="space-y-2">
                    <label className={labelClass}><TagIcon className="size-4 mr-2 text-purple-400" />Categoria *</label>
                    <select name="category" value={formData.category} onChange={handleChange} required className={inputClass}>
                        <option value="">Selecione...</option>
                        {CATEGORIES.map(c => <option key={c.value} value={c.value}>{c.label}</option>)}
                    </select>
                </div>

                <div className="space-y-2">
                    <label className={labelClass}><CurrencyDollarIcon className="size-4 mr-2 text-purple-400" />Valor *</label>
                    <input type="number" step="0.01" min="0.01" name="amount" value={formData.amount} onChange={handleChange} required className={inputClass} />
                </div>

                <div className="space-y-2">
                    <label className={labelClass}><CalendarIcon className="size-4 mr-2 text-purple-400" />Vencimento *</label>
                    <input type="date" name="due_date" value={formData.due_date} onChange={handleChange} required className={inputClass} />
                </div>

                <div className="space-y-2">
                    <label className={labelClass}><CreditCardIcon className="size-4 mr-2 text-purple-400" />Forma de Pagamento</label>
                    <select name="payment_method" value={formData.payment_method} onChange={handleChange} className={inputClass}>
                        <option value="">Selecione...</option>
                        {PAYMENT_METHODS.map(m => <option key={m} value={m}>{m}</option>)}
                    </select>
                </div>

                <div className="space-y-2">
                    <label className={labelClass}><FlagIcon className="size-4 mr-2 text-purple-400" />Status *</label>
                    <select name="status" value={formData.status} onChange={handleChange} required className={inputClass}>
                        {STATUSES.map(s => <option key={s.value} value={s.value}>{s.label}</option>)}
                    </select>
                </div>

                <div className="space-y-2">
                    <label className={labelClass}><CalendarDaysIcon className="size-4 mr-2 text-purple-400" />Data do Pagamento</label>
                    <input type="date" name="paid_at" value={formData.paid_at} onChange={handleChange} className={inputClass} />
                </div>
            </div>

            <div className="space-y-2">
                <label className={labelClass}><DocumentTextIcon className="size-4 mr-2 text-purple-400" />Observações</label>
                <textarea name="notes" value={formData.notes} onChange={handleChange} rows={3} className={inputClass} />
            </div>

            <div className="flex items-center justify-between p-4 bg-gray-800/30 rounded-lg border border-purple-500/20">
                <div className="flex items-center space-x-3">
                    <ArrowPathIcon className={`size-5 ${formData.recurring ? 'text-green-400' : 'text-gray-500'}`} />
                    <span className="font-medium text-gray-300">Custo recorrente</span>
                </div>
                <label className="relative inline-flex items-center cursor-pointer">
                    <input type="checkbox" name="recurring" checked={formData.recurring} onChange={handleChange} className="sr-only peer" />
                    <div className="w-12 h-6 bg-gray-700 peer-focus:outline-none rounded-full peer peer-checked:after:translate-x-6 peer-checked:after:border-white after:content-[''] after:absolute after:top-[2px] after:left-[2px] after:bg-white after:border-gray-300 after:border after:rounded-full after:h-5 after:w-5 after:transition-all peer-checked:bg-green-600"></div>
                </label>
            </div>

            <button type="submit" disabled={loading} className="w-full py-3 px-4 bg-gradient-to-r from-purple-600 to-pink-600 hover:from-purple-700 hover:to-pink-700 text-white font-semibold rounded-lg shadow-lg transition-all duration-300 transform hover:scale-105 focus:outline-none focus:ring-2 focus:ring-purple-500 focus:ring-offset-2 focus:ring-offset-gray-900 disabled:opacity-50 disabled:cursor-not-allowed">
                {loading ? (
                    <div className="flex items-center justify-center"><ArrowPathIcon className="size-4 mr-2 animate-spin" />Atualizando...</div>
                ) : (
                    <div className="flex items-center justify-center"><RocketLaunchIcon className="size-4 mr-2" />Atualizar Custo</div>
                )}
            </button>

            {message && (
                <div className={`p-4 rounded-lg border ${message.includes('sucesso') ? 'bg-green-900/30 border-green-500 text-green-400' : 'bg-red-900/30 border-red-500 text-red-400'}`}>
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

export default CostFormEdit;
