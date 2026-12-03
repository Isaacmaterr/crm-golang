import React, { useCallback, useEffect, useState } from 'react';
import api from '../../Service/api';
import { useParams } from 'react-router-dom';
import {
    BellAlertIcon, TagIcon, CurrencyDollarIcon, ClockIcon, Bars3BottomLeftIcon,
    PowerIcon, ArrowPathIcon, RocketLaunchIcon, ArchiveBoxIcon, PlusCircleIcon,
    LinkIcon, CheckCircleIcon, ExclamationTriangleIcon, TrashIcon,
} from '@heroicons/react/24/outline';

const CATEGORIES = ['Hair', 'Skin', 'Nail', 'Makeup', 'Other'];

function ServiceFormEdit() {
    const params = useParams();
    const [formData, setFormData] = useState(null);
    const [loading, setLoading] = useState(false);
    const [message, setMessage] = useState('');

    const [serviceProducts, setServiceProducts] = useState([]);
    const [availableProducts, setAvailableProducts] = useState([]);
    const [addForm, setAddForm] = useState({ product_id: '', quantity_used: '', sale_price_at_time: '', unit_cost_at_time: '' });
    const [addLoading, setAddLoading] = useState(false);
    const [addMessage, setAddMessage] = useState('');

    const loadService = useCallback(async () => {
        const response = await api.get('/logado/service/get/' + params.id);
        const s = response.data.service;
        setFormData({
            name: s.name || '',
            category: s.category || '',
            base_price: s.base_price || '',
            duration_minutes: s.duration_minutes || '',
            description: s.description || '',
            active: s.active ?? true,
        });
        setServiceProducts(s.products || []);
    }, [params.id]);

    const loadProducts = useCallback(async () => {
        try {
            const response = await api.post('/logado/product/list', { page: 1, page_size: 100 });
            setAvailableProducts(response.data.products || []);
        } catch (error) {
            console.error('Erro ao carregar produtos:', error);
        }
    }, []);

    useEffect(() => {
        loadService();
        loadProducts();
    }, [loadService, loadProducts]);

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
            const response = await api.post('/logado/service/updated/' + params.id, payload);
            if (response.data.ok) {
                setMessage('Serviço atualizado com sucesso!');
            } else {
                setMessage('Erro ao atualizar. Tente novamente.');
            }
        } catch (error) {
            setMessage('Erro de conexão. Verifique sua internet.');
        } finally {
            setLoading(false);
        }
    };

    const handleAddChange = (e) => {
        const { name, value } = e.target;
        setAddForm(prev => ({ ...prev, [name]: value }));
    };

    const handleAddProduct = async (e) => {
        e.preventDefault();
        setAddLoading(true);
        setAddMessage('');
        try {
            const payload = {
                product_id: parseInt(addForm.product_id),
                quantity_used: parseFloat(addForm.quantity_used) || 0,
                sale_price_at_time: parseFloat(addForm.sale_price_at_time) || 0,
                unit_cost_at_time: parseFloat(addForm.unit_cost_at_time) || 0,
            };
            await api.post(`/logado/service-product/${params.id}`, payload);
            setAddMessage('Produto vinculado com sucesso!');
            setAddForm({ product_id: '', quantity_used: '', sale_price_at_time: '', unit_cost_at_time: '' });
            await loadService();
        } catch (error) {
            setAddMessage('Erro ao vincular produto.');
        } finally {
            setAddLoading(false);
        }
    };

    const handleRemoveProduct = async (productId) => {
        if (!window.confirm('Deseja realmente remover este produto do serviço?')) return;
        try {
            await api.delete(`/logado/service-product/${params.id}/${productId}`);
            await loadService();
        } catch (error) {
            console.error('Erro ao remover produto:', error);
        }
    };

    if (!formData) return <p className="text-gray-400">Carregando...</p>;

    const inputClass = "w-full px-4 py-3 bg-gray-800/50 border border-purple-500/30 rounded-lg text-white placeholder-gray-500 focus:outline-none focus:ring-2 focus:ring-purple-500 focus:border-transparent transition-all duration-300";
    const labelClass = "flex items-center text-sm font-medium text-gray-300";

    return (
        <div className="space-y-10">
            {/* Formulário principal do serviço */}
            <form onSubmit={handleSubmit} className="space-y-6">
                <div className="grid grid-cols-1 md:grid-cols-2 gap-6">
                    <div className="space-y-2">
                        <label className={labelClass}><BellAlertIcon className="size-4 mr-2 text-purple-400" />Nome *</label>
                        <input type="text" name="name" value={formData.name} onChange={handleChange} required className={inputClass} />
                    </div>

                    <div className="space-y-2">
                        <label className={labelClass}><TagIcon className="size-4 mr-2 text-purple-400" />Categoria *</label>
                        <select name="category" value={formData.category} onChange={handleChange} required className={inputClass}>
                            <option value="">Selecione...</option>
                            {CATEGORIES.map(c => <option key={c} value={c}>{c}</option>)}
                        </select>
                    </div>

                    <div className="space-y-2">
                        <label className={labelClass}><CurrencyDollarIcon className="size-4 mr-2 text-purple-400" />Preço Base *</label>
                        <input type="number" step="0.01" name="base_price" value={formData.base_price} onChange={handleChange} required className={inputClass} />
                    </div>

                    <div className="space-y-2">
                        <label className={labelClass}><ClockIcon className="size-4 mr-2 text-purple-400" />Duração (minutos) *</label>
                        <input type="number" name="duration_minutes" value={formData.duration_minutes} onChange={handleChange} required min={1} className={inputClass} />
                    </div>
                </div>

                <div className="space-y-2">
                    <label className={labelClass}><Bars3BottomLeftIcon className="size-4 mr-2 text-purple-400" />Descrição</label>
                    <textarea name="description" value={formData.description} onChange={handleChange} rows={3} className={inputClass} />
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
                        <div className="flex items-center justify-center"><ArrowPathIcon className="size-4 mr-2 animate-spin" />Atualizando...</div>
                    ) : (
                        <div className="flex items-center justify-center"><RocketLaunchIcon className="size-4 mr-2" />Atualizar Serviço</div>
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

            {/* Seção de produtos vinculados */}
            <div className="space-y-6">
                <h2 className="flex items-center text-xl font-bold text-white border-b border-purple-500/30 pb-3">
                    <ArchiveBoxIcon className="size-5 mr-2 text-purple-400" />
                    Produtos Vinculados
                </h2>

                {/* Lista de produtos do serviço */}
                {serviceProducts.length > 0 ? (
                    <div className="overflow-x-auto rounded border border-gray-700">
                        <table className="min-w-full divide-y divide-gray-700">
                            <thead>
                                <tr className="*:font-medium *:text-gray-300">
                                    <th className="px-3 py-2 text-left whitespace-nowrap">Produto</th>
                                    <th className="px-3 py-2 text-left whitespace-nowrap">Qtd. Usada</th>
                                    <th className="px-3 py-2 text-left whitespace-nowrap">Custo Unit.</th>
                                    <th className="px-3 py-2 text-left whitespace-nowrap">Preço Venda</th>
                                    <th className="px-3 py-2 text-left whitespace-nowrap">Ação</th>
                                </tr>
                            </thead>
                            <tbody className="divide-y divide-gray-700">
                                {serviceProducts.map((sp) => (
                                    <tr key={sp.product_id} className="*:text-gray-300">
                                        <td className="px-3 py-2 whitespace-nowrap">{sp.name || sp.product_id}</td>
                                        <td className="px-3 py-2 whitespace-nowrap">{sp.quantity_used}</td>
                                        <td className="px-3 py-2 whitespace-nowrap">{sp.unit_cost_at_time ? `R$ ${Number(sp.unit_cost_at_time).toFixed(2)}` : '-'}</td>
                                        <td className="px-3 py-2 whitespace-nowrap">{sp.sale_price_at_time ? `R$ ${Number(sp.sale_price_at_time).toFixed(2)}` : '-'}</td>
                                        <td className="px-3 py-2 whitespace-nowrap">
                                            <button
                                                onClick={() => handleRemoveProduct(sp.product_id)}
                                                className="inline-flex items-center gap-1 bg-red-500 hover:bg-red-600 text-white px-3 py-1 rounded text-sm transition-colors"
                                            >
                                                <TrashIcon className="size-3.5" />
                                                Remover
                                            </button>
                                        </td>
                                    </tr>
                                ))}
                            </tbody>
                        </table>
                    </div>
                ) : (
                    <p className="text-gray-500 italic">Nenhum produto vinculado a este serviço.</p>
                )}

                {/* Formulário para adicionar produto */}
                <form onSubmit={handleAddProduct} className="p-4 bg-gray-800/30 rounded-lg border border-purple-500/20 space-y-4">
                    <h3 className="flex items-center text-sm font-semibold text-gray-300">
                        <PlusCircleIcon className="size-4 mr-2 text-purple-400" />
                        Adicionar Produto
                    </h3>
                    <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
                        <div className="space-y-1">
                            <label className="text-xs text-gray-400">Produto *</label>
                            <select name="product_id" value={addForm.product_id} onChange={handleAddChange} required className={inputClass}>
                                <option value="">Selecione...</option>
                                {availableProducts.map(p => (
                                    <option key={p.id} value={p.id}>{p.name}</option>
                                ))}
                            </select>
                        </div>

                        <div className="space-y-1">
                            <label className="text-xs text-gray-400">Quantidade Usada *</label>
                            <input type="number" step="0.01" name="quantity_used" value={addForm.quantity_used} onChange={handleAddChange} required className={inputClass} placeholder="0.00" />
                        </div>

                        <div className="space-y-1">
                            <label className="text-xs text-gray-400">Custo Unit. no Momento</label>
                            <input type="number" step="0.01" name="unit_cost_at_time" value={addForm.unit_cost_at_time} onChange={handleAddChange} className={inputClass} placeholder="0.00" />
                        </div>

                        <div className="space-y-1">
                            <label className="text-xs text-gray-400">Preço de Venda no Momento</label>
                            <input type="number" step="0.01" name="sale_price_at_time" value={addForm.sale_price_at_time} onChange={handleAddChange} className={inputClass} placeholder="0.00" />
                        </div>
                    </div>

                    <button type="submit" disabled={addLoading} className="py-2 px-6 bg-purple-600 hover:bg-purple-700 text-white font-semibold rounded-lg transition-all duration-300 disabled:opacity-50 disabled:cursor-not-allowed">
                        {addLoading ? (
                            <span className="inline-flex items-center"><ArrowPathIcon className="size-4 mr-2 animate-spin" />Vinculando...</span>
                        ) : (
                            <span className="inline-flex items-center"><LinkIcon className="size-4 mr-2" />Vincular Produto</span>
                        )}
                    </button>

                    {addMessage && (
                        <div className={`flex items-center p-3 rounded-lg border text-sm ${addMessage.includes('sucesso') ? 'bg-green-900/30 border-green-500 text-green-400' : 'bg-red-900/30 border-red-500 text-red-400'}`}>
                            {addMessage.includes('sucesso')
                                ? <CheckCircleIcon className="size-4 mr-2 shrink-0" />
                                : <ExclamationTriangleIcon className="size-4 mr-2 shrink-0" />}
                            {addMessage}
                        </div>
                    )}
                </form>
            </div>
        </div>
    );
}

export default ServiceFormEdit;
