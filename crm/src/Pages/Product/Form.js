import React, { useState } from 'react';
import api from '../../Service/api';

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
                        <i className="fas fa-box mr-2 text-purple-400"></i>
                        Nome *
                    </label>
                    <input type="text" name="name" value={formData.name} onChange={handleChange} required className={inputClass} placeholder="Ex: Shampoo Hidratante" />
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
                        Custo Unitário *
                    </label>
                    <input type="number" step="0.01" name="unit_cost" value={formData.unit_cost} onChange={handleChange} required className={inputClass} placeholder="0.00" />
                </div>

                <div className="space-y-2">
                    <label className={labelClass}>
                        <i className="fas fa-dollar-sign mr-2 text-purple-400"></i>
                        Preço de Venda
                    </label>
                    <input type="number" step="0.01" name="sale_price" value={formData.sale_price} onChange={handleChange} className={inputClass} placeholder="0.00" />
                </div>

                <div className="space-y-2">
                    <label className={labelClass}>
                        <i className="fas fa-percent mr-2 text-purple-400"></i>
                        Margem de Lucro (%)
                    </label>
                    <input type="number" step="0.01" name="profit_margin" value={formData.profit_margin} onChange={handleChange} className={inputClass} placeholder="0.00" />
                </div>

                <div className="space-y-2">
                    <label className={labelClass}>
                        <i className="fas fa-cubes mr-2 text-purple-400"></i>
                        Estoque
                    </label>
                    <input type="number" step="0.01" name="stock_quantity" value={formData.stock_quantity} onChange={handleChange} className={inputClass} placeholder="0" />
                </div>

                <div className="space-y-2">
                    <label className={labelClass}>
                        <i className="fas fa-exclamation-circle mr-2 text-purple-400"></i>
                        Estoque Mínimo
                    </label>
                    <input type="number" step="0.01" name="minimum_quantity" value={formData.minimum_quantity} onChange={handleChange} className={inputClass} placeholder="0" />
                </div>

                <div className="space-y-2">
                    <label className={labelClass}>
                        <i className="fas fa-ruler mr-2 text-purple-400"></i>
                        Unidade de Medida
                    </label>
                    <select name="unit_of_measure" value={formData.unit_of_measure} onChange={handleChange} className={inputClass}>
                        <option value="">Selecione...</option>
                        {UNITS.map(u => <option key={u} value={u}>{u}</option>)}
                    </select>
                </div>

                <div className="space-y-2">
                    <label className={labelClass}>
                        <i className="fas fa-industry mr-2 text-purple-400"></i>
                        Marca
                    </label>
                    <input type="text" name="brand" value={formData.brand} onChange={handleChange} className={inputClass} placeholder="Ex: L'Oréal" />
                </div>

                <div className="space-y-2">
                    <label className={labelClass}>
                        <i className="fas fa-truck mr-2 text-purple-400"></i>
                        Fornecedor
                    </label>
                    <input type="text" name="supplier" value={formData.supplier} onChange={handleChange} className={inputClass} placeholder="Ex: Distribuidora ABC" />
                </div>

                <div className="space-y-2">
                    <label className={labelClass}>
                        <i className="fas fa-calendar mr-2 text-purple-400"></i>
                        Data de Validade
                    </label>
                    <input type="date" name="expiry_date" value={formData.expiry_date} onChange={handleChange} className={inputClass} />
                </div>
            </div>

            <div className="space-y-2">
                <label className={labelClass}>
                    <i className="fas fa-align-left mr-2 text-purple-400"></i>
                    Descrição
                </label>
                <textarea name="description" value={formData.description} onChange={handleChange} rows={3} className={inputClass} placeholder="Descrição do produto..." />
            </div>

            <div className="flex items-center justify-between p-4 bg-gray-800/30 rounded-lg border border-purple-500/20">
                <div className="flex items-center space-x-3">
                    <i className={`fas fa-power-off text-lg ${formData.active ? 'text-green-400' : 'text-gray-500'}`}></i>
                    <span className="font-medium text-gray-300">Produto ativo</span>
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
                    <div className="flex items-center justify-center"><i className="fas fa-rocket mr-2"></i>Cadastrar Produto</div>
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

export default ProductForm;
