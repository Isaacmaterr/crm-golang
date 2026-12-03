import React, { useState } from 'react';
import api from '../../Service/api';
import {
    CubeIcon, TagIcon, CurrencyDollarIcon, ReceiptPercentIcon, ArchiveBoxIcon,
    ExclamationCircleIcon, BeakerIcon, SwatchIcon, TruckIcon, CalendarIcon,
    Bars3BottomLeftIcon, PowerIcon, ArrowPathIcon, RocketLaunchIcon,
    CheckCircleIcon, ExclamationTriangleIcon,
} from '@heroicons/react/24/outline';

const CATEGORIES = ['Hair', 'Skin', 'Nail', 'Makeup', 'Others'];
const UNITS = ['unit', 'ml', 'g', 'kg', 'l'];

function ProductForm() {
    const [formData, setFormData] = useState({
        name: '',
        category: '',
        unit_cost: '',
        brand: '',
        description: '',
        expiry_date: '',
        minimum_quantity: '',
        profit_margin: '',
        sale_price: '',
        stock_quantity: '',
        supplier: '',
        unit_of_measure: '',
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
                unit_cost: parseFloat(formData.unit_cost) || 0,
                sale_price: parseFloat(formData.sale_price) || 0,
                profit_margin: parseFloat(formData.profit_margin) || 0,
                stock_quantity: parseFloat(formData.stock_quantity) || 0,
                minimum_quantity: parseFloat(formData.minimum_quantity) || 0,
            };
            const response = await api.post('/logado/product/created', payload);
            if (response.data.ok) {
                setMessage('Produto cadastrado com sucesso!');
                setFormData({
                    name: '', category: '', unit_cost: '', brand: '', description: '',
                    expiry_date: '', minimum_quantity: '', profit_margin: '', sale_price: '',
                    stock_quantity: '', supplier: '', unit_of_measure: '', active: true,
                });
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
                        <CubeIcon className="size-4 mr-2 text-purple-400" />
                        Nome *
                    </label>
                    <input type="text" name="name" value={formData.name} onChange={handleChange} required className={inputClass} placeholder="Ex: Shampoo Hidratante" />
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
                        Custo Unitário *
                    </label>
                    <input type="number" step="0.01" name="unit_cost" value={formData.unit_cost} onChange={handleChange} required className={inputClass} placeholder="0.00" />
                </div>

                <div className="space-y-2">
                    <label className={labelClass}>
                        <CurrencyDollarIcon className="size-4 mr-2 text-purple-400" />
                        Preço de Venda
                    </label>
                    <input type="number" step="0.01" name="sale_price" value={formData.sale_price} onChange={handleChange} className={inputClass} placeholder="0.00" />
                </div>

                <div className="space-y-2">
                    <label className={labelClass}>
                        <ReceiptPercentIcon className="size-4 mr-2 text-purple-400" />
                        Margem de Lucro (%)
                    </label>
                    <input type="number" step="0.01" name="profit_margin" value={formData.profit_margin} onChange={handleChange} className={inputClass} placeholder="0.00" />
                </div>

                <div className="space-y-2">
                    <label className={labelClass}>
                        <ArchiveBoxIcon className="size-4 mr-2 text-purple-400" />
                        Estoque
                    </label>
                    <input type="number" step="0.01" name="stock_quantity" value={formData.stock_quantity} onChange={handleChange} className={inputClass} placeholder="0" />
                </div>

                <div className="space-y-2">
                    <label className={labelClass}>
                        <ExclamationCircleIcon className="size-4 mr-2 text-purple-400" />
                        Estoque Mínimo
                    </label>
                    <input type="number" step="0.01" name="minimum_quantity" value={formData.minimum_quantity} onChange={handleChange} className={inputClass} placeholder="0" />
                </div>

                <div className="space-y-2">
                    <label className={labelClass}>
                        <BeakerIcon className="size-4 mr-2 text-purple-400" />
                        Unidade de Medida
                    </label>
                    <select name="unit_of_measure" value={formData.unit_of_measure} onChange={handleChange} className={inputClass}>
                        <option value="">Selecione...</option>
                        {UNITS.map(u => <option key={u} value={u}>{u}</option>)}
                    </select>
                </div>

                <div className="space-y-2">
                    <label className={labelClass}>
                        <SwatchIcon className="size-4 mr-2 text-purple-400" />
                        Marca
                    </label>
                    <input type="text" name="brand" value={formData.brand} onChange={handleChange} className={inputClass} placeholder="Ex: L'Oréal" />
                </div>

                <div className="space-y-2">
                    <label className={labelClass}>
                        <TruckIcon className="size-4 mr-2 text-purple-400" />
                        Fornecedor
                    </label>
                    <input type="text" name="supplier" value={formData.supplier} onChange={handleChange} className={inputClass} placeholder="Ex: Distribuidora ABC" />
                </div>

                <div className="space-y-2">
                    <label className={labelClass}>
                        <CalendarIcon className="size-4 mr-2 text-purple-400" />
                        Data de Validade
                    </label>
                    <input type="date" name="expiry_date" value={formData.expiry_date} onChange={handleChange} className={inputClass} />
                </div>
            </div>

            <div className="space-y-2">
                <label className={labelClass}>
                    <Bars3BottomLeftIcon className="size-4 mr-2 text-purple-400" />
                    Descrição
                </label>
                <textarea name="description" value={formData.description} onChange={handleChange} rows={3} className={inputClass} placeholder="Descrição do produto..." />
            </div>

            <div className="flex items-center justify-between p-4 bg-gray-800/30 rounded-lg border border-purple-500/20">
                <div className="flex items-center space-x-3">
                    <PowerIcon className={`size-5 ${formData.active ? 'text-green-400' : 'text-gray-500'}`} />
                    <span className="font-medium text-gray-300">Produto ativo</span>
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
                    <div className="flex items-center justify-center"><RocketLaunchIcon className="size-4 mr-2" />Cadastrar Produto</div>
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

export default ProductForm;
