import React, { useEffect, useState } from 'react';
import api from '../../Service/api';
import {
    BellAlertIcon, TagIcon, CurrencyDollarIcon, ClockIcon, Bars3BottomLeftIcon,
    PowerIcon, ArrowPathIcon, RocketLaunchIcon, LinkIcon, CheckCircleIcon,
    ExclamationTriangleIcon, TrashIcon,
} from '@heroicons/react/24/outline';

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
    const [serviceId, setServiceId] = useState(null);
    const [serviceProducts, setServiceProducts] = useState([]);
    const [availableProducts, setAvailableProducts] = useState([]);
    const [addForm, setAddForm] = useState({ product_id: '', quantity_used: '', sale_price_at_time: '', unit_cost_at_time: '' });
    const [addLoading, setAddLoading] = useState(false);
    const [addMessage, setAddMessage] = useState('');

    useEffect(() => {
        const loadProducts = async () => {
            try {
                const response = await api.post('/logado/product/list', { page: 1, page_size: 100 });
                setAvailableProducts(response.data.products || []);
            } catch (error) {
                console.error('Erro ao carregar produtos disponíveis:', error);
            }
        };

        loadProducts();
    }, []);

    const handleChange = (e) => {
        const { name, value, type, checked } = e.target;
        setFormData(prev => ({ ...prev, [name]: type === 'checkbox' ? checked : value }));
    };

    const loadServiceProducts = async (id) => {
        if (!id) return;
        try {
            const response = await api.get(`/logado/service/get/${id}`);
            const s = response.data.service || {};
            setServiceProducts(s.products || []);
        } catch (error) {
            console.error('Erro ao carregar produtos do serviço:', error);
        }
    };

    const handleAddChange = (e) => {
        const { name, value } = e.target;
        setAddForm(prev => ({ ...prev, [name]: value }));
    };

    const handleAddProduct = async (e) => {
        e.preventDefault();
        if (!serviceId) {
            setAddMessage('Salve o serviço antes de adicionar produtos.');
            return;
        }
        setAddLoading(true);
        setAddMessage('');
        try {
            const payload = {
                product_id: parseInt(addForm.product_id, 10),
                quantity_used: parseFloat(addForm.quantity_used) || 0,
                sale_price_at_time: parseFloat(addForm.sale_price_at_time) || 0,
                unit_cost_at_time: parseFloat(addForm.unit_cost_at_time) || 0,
            };
            await api.post(`/logado/service-product/${serviceId}`, payload);
            setAddMessage('Produto vinculado com sucesso!');
            setAddForm({ product_id: '', quantity_used: '', sale_price_at_time: '', unit_cost_at_time: '' });
            await loadServiceProducts(serviceId);
        } catch (error) {
            setAddMessage('Erro ao vincular produto.');
        } finally {
            setAddLoading(false);
        }
    };

    const handleRemoveProduct = async (productId) => {
        if (!serviceId) return;
        if (!window.confirm('Deseja realmente remover este produto do serviço?')) return;
        try {
            await api.delete(`/logado/service-product/${serviceId}/${productId}`);
            await loadServiceProducts(serviceId);
        } catch (error) {
            console.error('Erro ao remover produto:', error);
        }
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
            const newService = response.data.service || response.data;
            const newServiceId = newService?.id || newService?.service_id || newService?.serviceId || response.data.id || null;
            const success = response.status === 200 && (response.data.ok !== false || !!newServiceId);

            if (success) {
                setMessage('Serviço cadastrado com sucesso!');
                if (newServiceId) {
                    setServiceId(newServiceId);
                    await loadServiceProducts(newServiceId);
                }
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
                        <BellAlertIcon className="size-4 mr-2 text-purple-400" />
                        Nome *
                    </label>
                    <input type="text" name="name" value={formData.name} onChange={handleChange} required className={inputClass} placeholder="Ex: Corte Feminino" />
                </div>

                <div className="space-y-2">
                    <label className={labelClass}>
                        <TagIcon className="size-4 mr-2 text-purple-400" />
                        Categoria *
                    </label>
                    <select name="category" value={formData.category} onChange={handleChange} required className={inputClass}>
                        <option value="">Selecione...</option>
                        {CATEGORIES.map(c => <option key={c} value={c}>{c}</option>)}
                    </select>
                </div>

                <div className="space-y-2">
                    <label className={labelClass}>
                        <CurrencyDollarIcon className="size-4 mr-2 text-purple-400" />
                        Preço Base *
                    </label>
                    <input type="number" step="0.01" name="base_price" value={formData.base_price} onChange={handleChange} required className={inputClass} placeholder="0.00" />
                </div>

                <div className="space-y-2">
                    <label className={labelClass}>
                        <ClockIcon className="size-4 mr-2 text-purple-400" />
                        Duração (minutos) *
                    </label>
                    <input type="number" name="duration_minutes" value={formData.duration_minutes} onChange={handleChange} required min={1} className={inputClass} placeholder="Ex: 60" />
                </div>
            </div>

            <div className="space-y-2">
                <label className={labelClass}>
                    <Bars3BottomLeftIcon className="size-4 mr-2 text-purple-400" />
                    Descrição
                </label>
                <textarea name="description" value={formData.description} onChange={handleChange} rows={3} className={inputClass} placeholder="Descrição do serviço..." />
            </div>

            <div className="flex items-center justify-between p-4 bg-gray-800/30 rounded-lg border border-purple-500/20">
                <div className="flex items-center space-x-3">
                    <PowerIcon className={`size-5 ${formData.active ? 'text-green-400' : 'text-gray-500'}`} />
                    <span className="font-medium text-gray-300">Serviço ativo</span>
                </div>
                <label className="relative inline-flex items-center cursor-pointer">
                    <input type="checkbox" name="active" checked={formData.active} onChange={handleChange} className="sr-only peer" />
                    <div className="w-12 h-6 bg-gray-700 peer-focus:outline-none rounded-full peer peer-checked:after:translate-x-6 peer-checked:after:border-white after:content-[''] after:absolute after:top-[2px] after:left-[2px] after:bg-white after:border-gray-300 after:border after:rounded-full after:h-5 after:w-5 after:transition-all peer-checked:bg-green-600"></div>
                </label>
            </div>

            <button type="submit" disabled={loading} className="w-full py-3 px-4 bg-gradient-to-r from-purple-600 to-pink-600 hover:from-purple-700 hover:to-pink-700 text-white font-semibold rounded-lg shadow-lg transition-all duration-300 transform hover:scale-105 focus:outline-none focus:ring-2 focus:ring-purple-500 focus:ring-offset-2 focus:ring-offset-gray-900 disabled:opacity-50 disabled:cursor-not-allowed">
                {loading ? (
                    <div className="flex items-center justify-center"><ArrowPathIcon className="size-4 mr-2 animate-spin" />Cadastrando...</div>
                ) : (
                    <div className="flex items-center justify-center"><RocketLaunchIcon className="size-4 mr-2" />Cadastrar Serviço</div>
                )}
            </button>

            {serviceId && (
                <div className="space-y-6 pt-6 border-t border-purple-500/20">
                    <div className="flex items-center gap-2 text-white text-lg font-semibold">
                        <LinkIcon className="size-5 text-purple-400" />
                        Produto x Serviço
                    </div>

                    <div className="space-y-4">
                        <div className="overflow-x-auto rounded-lg border border-gray-700 bg-gray-900/40">
                            <table className="min-w-full divide-y divide-gray-700">
                                <thead>
                                    <tr className="text-left text-sm text-gray-300">
                                        <th className="px-3 py-2">Produto</th>
                                        <th className="px-3 py-2">Qtd. Usada</th>
                                        <th className="px-3 py-2">Custo Unit.</th>
                                        <th className="px-3 py-2">Preço Venda</th>
                                        <th className="px-3 py-2">Ação</th>
                                    </tr>
                                </thead>
                                <tbody className="divide-y divide-gray-700 text-gray-200">
                                    {serviceProducts.length > 0 ? serviceProducts.map((item) => (
                                        <tr key={item.product_id}>
                                            <td className="px-3 py-2 whitespace-nowrap">{item.name || item.product_id}</td>
                                            <td className="px-3 py-2 whitespace-nowrap">{item.quantity_used}</td>
                                            <td className="px-3 py-2 whitespace-nowrap">{item.unit_cost_at_time ? `R$ ${Number(item.unit_cost_at_time).toFixed(2)}` : '-'}</td>
                                            <td className="px-3 py-2 whitespace-nowrap">{item.sale_price_at_time ? `R$ ${Number(item.sale_price_at_time).toFixed(2)}` : '-'}</td>
                                            <td className="px-3 py-2 whitespace-nowrap">
                                                <button
                                                    type="button"
                                                    onClick={() => handleRemoveProduct(item.product_id)}
                                                    className="inline-flex items-center gap-1 bg-red-500 hover:bg-red-600 text-white px-3 py-1 rounded text-sm"
                                                >
                                                    <TrashIcon className="size-3.5" />
                                                    Remover
                                                </button>
                                            </td>
                                        </tr>
                                    )) : (
                                        <tr>
                                            <td colSpan="5" className="px-3 py-4 text-gray-400">Nenhum produto vinculado a este serviço ainda.</td>
                                        </tr>
                                    )}
                                </tbody>
                            </table>
                        </div>

                        <form onSubmit={handleAddProduct} className="space-y-4 p-4 rounded-lg border border-purple-500/20 bg-gray-900/60">
                            <div className="text-sm font-medium text-gray-300">Adicionar produto ao serviço</div>
                            <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
                                <div className="space-y-2">
                                    <label className="text-sm text-gray-400">Produto *</label>
                                    <select name="product_id" value={addForm.product_id} onChange={handleAddChange} required className={inputClass}>
                                        <option value="">Selecione...</option>
                                        {availableProducts.map((product) => (
                                            <option key={product.id} value={product.id}>{product.name}</option>
                                        ))}
                                    </select>
                                </div>
                                <div className="space-y-2">
                                    <label className="text-sm text-gray-400">Quantidade usada *</label>
                                    <input type="number" step="0.01" name="quantity_used" value={addForm.quantity_used} onChange={handleAddChange} required className={inputClass} placeholder="0.00" />
                                </div>
                                <div className="space-y-2">
                                    <label className="text-sm text-gray-400">Custo unitário</label>
                                    <input type="number" step="0.01" name="unit_cost_at_time" value={addForm.unit_cost_at_time} onChange={handleAddChange} className={inputClass} placeholder="0.00" />
                                </div>
                                <div className="space-y-2">
                                    <label className="text-sm text-gray-400">Preço de venda</label>
                                    <input type="number" step="0.01" name="sale_price_at_time" value={addForm.sale_price_at_time} onChange={handleAddChange} className={inputClass} placeholder="0.00" />
                                </div>
                            </div>
                            <div className="flex flex-col gap-3 md:flex-row md:items-center md:justify-between">
                                <button type="submit" disabled={addLoading} className="inline-flex items-center justify-center rounded-lg bg-purple-600 px-4 py-2 text-white transition hover:bg-purple-700 disabled:opacity-50 disabled:cursor-not-allowed">
                                    {addLoading ? 'Vinculando...' : 'Adicionar Produto'}
                                </button>
                                {addMessage && (
                                    <div className={`rounded-lg px-3 py-2 text-sm ${addMessage.includes('sucesso') ? 'bg-green-900/30 border border-green-500 text-green-300' : 'bg-red-900/30 border border-red-500 text-red-300'}`}>
                                        {addMessage}
                                    </div>
                                )}
                            </div>
                        </form>
                    </div>
                </div>
            )}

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

export default ServiceForm;
