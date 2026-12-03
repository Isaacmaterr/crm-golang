import React, { useEffect, useState } from 'react';
import api from '../../Service/api';
import { useNavigate } from 'react-router-dom';
import {
    UserIcon, MagnifyingGlassIcon, WrenchScrewdriverIcon, CubeIcon,
    TrashIcon, CalendarIcon, Bars3BottomLeftIcon, ReceiptPercentIcon,
    ArrowPathIcon, RocketLaunchIcon, ExclamationTriangleIcon,
    XMarkIcon,
} from '@heroicons/react/24/outline';

const inputClass = "w-full px-4 py-3 bg-gray-800/50 border border-purple-500/30 rounded-lg text-white placeholder-gray-500 focus:outline-none focus:ring-2 focus:ring-purple-500 focus:border-transparent transition-all duration-300";
const labelClass = "flex items-center text-sm font-medium text-gray-300";

const formatCurrency = (value) =>
    new Intl.NumberFormat('pt-BR', { style: 'currency', currency: 'BRL' }).format(value || 0);

const initials = (name = '') => {
    const parts = name.trim().split(/\s+/);
    const first = parts[0]?.[0] || '';
    const last = parts.length > 1 ? parts[parts.length - 1][0] : '';
    return (first + last).toUpperCase();
};

function SearchAddField({ icon: Icon, placeholder, endpoint, resultsKey, excludeIds = [], pageSize = 10, onSelect, clientFilter = false }) {
    const [query, setQuery] = useState('');
    const [results, setResults] = useState([]);
    const [open, setOpen] = useState(false);
    const [loading, setLoading] = useState(false);

    useEffect(() => {
        if (!query.trim()) {
            setResults([]);
            return;
        }
        setLoading(true);
        const timer = setTimeout(async () => {
            try {
                const response = await api.post(endpoint, { page: 1, page_size: pageSize, name: query });
                let items = response.data[resultsKey] || [];
                if (clientFilter) {
                    const q = query.trim().toLowerCase();
                    items = items.filter((item) => (item.name || '').toLowerCase().includes(q));
                }
                items = items.filter((item) => !excludeIds.includes(item.id));
                setResults(items);
            } catch (error) {
                setResults([]);
            } finally {
                setLoading(false);
            }
        }, 300);
        return () => clearTimeout(timer);
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, [query, endpoint, resultsKey, clientFilter, pageSize, excludeIds.join(',')]);

    const handleSelect = (item) => {
        onSelect(item);
        setQuery('');
        setResults([]);
        setOpen(false);
    };

    return (
        <div className="relative">
            <Icon className="pointer-events-none absolute left-3.5 top-1/2 -translate-y-1/2 size-4 text-purple-400" />
            <input
                type="text"
                value={query}
                onChange={(e) => { setQuery(e.target.value); setOpen(true); }}
                onFocus={() => setOpen(true)}
                onBlur={() => setTimeout(() => setOpen(false), 150)}
                placeholder={placeholder}
                autoComplete="off"
                className={inputClass + " pl-10"}
            />
            {open && query.trim() && (
                <ul className="absolute z-10 mt-1.5 w-full max-h-56 overflow-auto rounded-lg border border-purple-500/30 bg-gray-800 shadow-lg text-sm">
                    {loading && <li className="px-4 py-3 text-gray-400">Buscando...</li>}
                    {!loading && results.length === 0 && (
                        <li className="px-4 py-3 text-gray-400">Nenhum resultado encontrado</li>
                    )}
                    {!loading && results.map((item) => (
                        <li
                            key={item.id}
                            onMouseDown={(e) => { e.preventDefault(); handleSelect(item); }}
                            className="flex items-center justify-between gap-3 px-4 py-2.5 cursor-pointer hover:bg-white/5 text-white"
                        >
                            <span className="font-medium">{item.name}</span>
                            {item.category && <span className="text-xs text-gray-400 whitespace-nowrap">{item.category}</span>}
                        </li>
                    ))}
                </ul>
            )}
        </div>
    );
}

function SaleForm() {
    const navigate = useNavigate();
    const [loading, setLoading] = useState(false);
    const [error, setError] = useState('');
    const [scheduledAt, setScheduledAt] = useState('');
    const [notes, setNotes] = useState('');

    const [clientQuery, setClientQuery] = useState('');
    const [clientResults, setClientResults] = useState([]);
    const [clientOpen, setClientOpen] = useState(false);
    const [clientLoading, setClientLoading] = useState(false);
    const [selectedClient, setSelectedClient] = useState(null);

    const [services, setServices] = useState([]);
    const [products, setProducts] = useState([]);

    useEffect(() => {
        if (!clientQuery.trim()) {
            setClientResults([]);
            return;
        }
        setClientLoading(true);
        const timer = setTimeout(async () => {
            try {
                const response = await api.post('/logado/client/list', { page: 1, page_size: 10, name: clientQuery });
                setClientResults(response.data.clients || []);
            } catch (error) {
                setClientResults([]);
            } finally {
                setClientLoading(false);
            }
        }, 300);
        return () => clearTimeout(timer);
    }, [clientQuery]);

    const handleSelectClient = (client) => {
        setSelectedClient(client);
        setClientQuery('');
        setClientResults([]);
        setClientOpen(false);
    };

    const handleAddService = (service) => {
        setServices((prev) => {
            if (prev.some((s) => s.service_id === service.id)) return prev;
            return [...prev, { service_id: service.id, name: service.name, price: service.base_price || 0 }];
        });
    };

    const handleRemoveService = (serviceId) => {
        setServices((prev) => prev.filter((s) => s.service_id !== serviceId));
    };

    const handleServicePriceChange = (serviceId, price) => {
        setServices((prev) => prev.map((s) => (s.service_id === serviceId ? { ...s, price } : s)));
    };

    const handleAddProduct = (product) => {
        setProducts((prev) => {
            if (prev.some((p) => p.product_id === product.id)) return prev;
            return [...prev, { product_id: product.id, name: product.name, quantity: 1, price: product.sale_price || 0 }];
        });
    };

    const handleRemoveProduct = (productId) => {
        setProducts((prev) => prev.filter((p) => p.product_id !== productId));
    };

    const handleProductFieldChange = (productId, field, value) => {
        setProducts((prev) => prev.map((p) => (p.product_id === productId ? { ...p, [field]: value } : p)));
    };

    const handleProductQtyStep = (productId, delta) => {
        setProducts((prev) => prev.map((p) => {
            if (p.product_id !== productId) return p;
            const next = Math.max(1, (parseFloat(p.quantity) || 0) + delta);
            return { ...p, quantity: next };
        }));
    };

    const subtotalServices = services.reduce((sum, s) => sum + (parseFloat(s.price) || 0), 0);
    const subtotalProducts = products.reduce((sum, p) => sum + (parseFloat(p.price) || 0) * (parseFloat(p.quantity) || 0), 0);
    const totalPrice = subtotalServices + subtotalProducts;
    const itemCount = services.length + products.reduce((sum, p) => sum + (parseFloat(p.quantity) || 0), 0);
    const canSubmit = !!selectedClient && (services.length > 0 || products.length > 0);

    const handleSubmit = async (e) => {
        e.preventDefault();
        setError('');

        if (!selectedClient) {
            setError('Selecione um cliente válido na busca.');
            return;
        }
        if (services.length === 0 && products.length === 0) {
            setError('Adicione ao menos um serviço ou produto à venda.');
            return;
        }
        if (services.some((s) => !parseFloat(s.price))) {
            setError('Informe um valor válido para cada serviço adicionado.');
            return;
        }
        if (products.some((p) => !parseFloat(p.price) || !parseFloat(p.quantity))) {
            setError('Informe uma quantidade e um valor válidos para cada produto adicionado.');
            return;
        }
        if (!scheduledAt) {
            setError('Informe a data e hora agendada da venda.');
            return;
        }

        setLoading(true);
        try {
            await api.post('/logado/sale/created', {
                client_id: selectedClient.id,
                services: services.map((s) => ({ service_id: s.service_id, price: parseFloat(s.price) })),
                products: products.map((p) => ({ product_id: p.product_id, quantity: parseFloat(p.quantity), price: parseFloat(p.price) })),
                total_price: totalPrice,
                scheduled_at: scheduledAt,
                notes,
            });
            navigate('/dashboard/vendas');
        } catch (err) {
            setError(err.response?.data?.error || 'Erro ao registrar venda.');
        } finally {
            setLoading(false);
        }
    };

    return (
        <form onSubmit={handleSubmit} className="grid grid-cols-1 lg:grid-cols-3 gap-6">
            <div className="lg:col-span-2 space-y-6">

                {error && (
                    <div className="p-4 rounded-lg border bg-red-900/30 border-red-500 text-red-400">
                        <div className="flex items-center">
                            <ExclamationTriangleIcon className="size-4 mr-2 shrink-0" />
                            {error}
                        </div>
                    </div>
                )}

                <div className="space-y-2">
                    <label className={labelClass}>
                        <UserIcon className="size-4 mr-2 text-purple-400" />
                        Cliente *
                    </label>

                    {selectedClient ? (
                        <div className="flex items-center justify-between gap-3 bg-purple-600/10 border border-purple-500/30 rounded-lg px-4 py-3">
                            <div className="flex items-center gap-3 min-w-0">
                                <div className="shrink-0 w-10 h-10 rounded-full bg-gradient-to-br from-purple-600 to-pink-600 flex items-center justify-center text-white font-bold text-sm">
                                    {initials(selectedClient.name)}
                                </div>
                                <div className="min-w-0">
                                    <div className="text-white font-medium truncate">{selectedClient.name}</div>
                                    <div className="text-gray-400 text-xs truncate">{selectedClient.email}{selectedClient.phone ? ` · ${selectedClient.phone}` : ''}</div>
                                </div>
                            </div>
                            <button
                                type="button"
                                onClick={() => setSelectedClient(null)}
                                className="shrink-0 inline-flex items-center gap-1 text-sm text-gray-300 hover:text-white border border-gray-600 hover:border-gray-500 rounded-lg px-3 py-1.5 transition-colors"
                            >
                                <XMarkIcon className="size-3.5" />
                                Trocar
                            </button>
                        </div>
                    ) : (
                        <div className="relative">
                            <MagnifyingGlassIcon className="pointer-events-none absolute left-3.5 top-1/2 -translate-y-1/2 size-4 text-purple-400" />
                            <input
                                type="text"
                                value={clientQuery}
                                onChange={(e) => { setClientQuery(e.target.value); setClientOpen(true); }}
                                onFocus={() => setClientOpen(true)}
                                onBlur={() => setTimeout(() => setClientOpen(false), 150)}
                                placeholder="Busque pelo nome do cliente..."
                                autoComplete="off"
                                className={inputClass + " pl-10"}
                            />
                            {clientOpen && clientQuery.trim() && (
                                <ul className="absolute z-10 mt-1.5 w-full max-h-56 overflow-auto rounded-lg border border-purple-500/30 bg-gray-800 shadow-lg text-sm">
                                    {clientLoading && <li className="px-4 py-3 text-gray-400">Buscando...</li>}
                                    {!clientLoading && clientResults.length === 0 && (
                                        <li className="px-4 py-3 text-gray-400">Nenhum cliente encontrado</li>
                                    )}
                                    {!clientLoading && clientResults.map((item) => (
                                        <li
                                            key={item.id}
                                            onMouseDown={(e) => { e.preventDefault(); handleSelectClient(item); }}
                                            className="px-4 py-2.5 cursor-pointer hover:bg-white/5 text-white"
                                        >
                                            <div className="font-medium">{item.name}</div>
                                            {item.email && <div className="text-xs text-gray-400">{item.email}</div>}
                                        </li>
                                    ))}
                                </ul>
                            )}
                        </div>
                    )}
                </div>

                <div className="space-y-3 p-4 rounded-lg border border-purple-500/20 bg-gray-800/30">
                    <h3 className={labelClass}>
                        <WrenchScrewdriverIcon className="size-4 mr-2 text-purple-400" />
                        Serviços
                    </h3>

                    <SearchAddField
                        icon={MagnifyingGlassIcon}
                        placeholder="Busque pelo nome do serviço..."
                        endpoint="/logado/service/list"
                        resultsKey="services"
                        excludeIds={services.map((s) => s.service_id)}
                        onSelect={handleAddService}
                    />

                    {services.length > 0 ? (
                        <ul className="divide-y divide-gray-700/60 rounded-lg border border-gray-700 overflow-hidden">
                            {services.map((s) => (
                                <li key={s.service_id} className="flex items-center gap-3 px-3 py-2.5 bg-gray-900/30">
                                    <span className="flex-1 text-sm text-white truncate">{s.name}</span>
                                    <div className="relative">
                                        <span className="absolute left-2.5 top-1/2 -translate-y-1/2 text-xs text-gray-500">R$</span>
                                        <input
                                            type="number"
                                            min="0"
                                            step="0.01"
                                            value={s.price}
                                            onChange={(e) => handleServicePriceChange(s.service_id, e.target.value)}
                                            className="w-28 pl-8 pr-2 py-1.5 rounded border border-gray-600 bg-gray-800 text-sm text-white focus:outline-none focus:ring-2 focus:ring-purple-500"
                                        />
                                    </div>
                                    <button
                                        type="button"
                                        onClick={() => handleRemoveService(s.service_id)}
                                        className="shrink-0 size-8 flex items-center justify-center rounded-lg bg-red-500/10 text-red-400 hover:bg-red-500/20 transition-colors"
                                        aria-label="Remover serviço"
                                    >
                                        <TrashIcon className="size-4" />
                                    </button>
                                </li>
                            ))}
                        </ul>
                    ) : (
                        <p className="text-xs text-gray-500 px-1">Nenhum serviço adicionado.</p>
                    )}
                </div>

                <div className="space-y-3 p-4 rounded-lg border border-purple-500/20 bg-gray-800/30">
                    <h3 className={labelClass}>
                        <CubeIcon className="size-4 mr-2 text-purple-400" />
                        Produtos
                    </h3>

                    <SearchAddField
                        icon={MagnifyingGlassIcon}
                        placeholder="Busque pelo nome do produto..."
                        endpoint="/logado/product/list"
                        resultsKey="products"
                        pageSize={100}
                        clientFilter
                        excludeIds={products.map((p) => p.product_id)}
                        onSelect={handleAddProduct}
                    />

                    {products.length > 0 ? (
                        <ul className="divide-y divide-gray-700/60 rounded-lg border border-gray-700 overflow-hidden">
                            {products.map((p) => (
                                <li key={p.product_id} className="flex items-center gap-3 px-3 py-2.5 bg-gray-900/30 flex-wrap">
                                    <span className="flex-1 min-w-[120px] text-sm text-white truncate">{p.name}</span>

                                    <div className="flex items-center gap-1.5 bg-gray-800 border border-gray-600 rounded-lg px-1.5 py-1">
                                        <button
                                            type="button"
                                            onClick={() => handleProductQtyStep(p.product_id, -1)}
                                            className="size-6 flex items-center justify-center rounded text-gray-300 hover:bg-white/10"
                                            aria-label="Diminuir quantidade"
                                        >−</button>
                                        <input
                                            type="number"
                                            min="0.01"
                                            step="0.01"
                                            value={p.quantity}
                                            onChange={(e) => handleProductFieldChange(p.product_id, 'quantity', e.target.value)}
                                            className="w-12 bg-transparent text-center text-sm text-white focus:outline-none"
                                        />
                                        <button
                                            type="button"
                                            onClick={() => handleProductQtyStep(p.product_id, 1)}
                                            className="size-6 flex items-center justify-center rounded text-gray-300 hover:bg-white/10"
                                            aria-label="Aumentar quantidade"
                                        >+</button>
                                    </div>

                                    <div className="relative">
                                        <span className="absolute left-2.5 top-1/2 -translate-y-1/2 text-xs text-gray-500">R$</span>
                                        <input
                                            type="number"
                                            min="0"
                                            step="0.01"
                                            value={p.price}
                                            onChange={(e) => handleProductFieldChange(p.product_id, 'price', e.target.value)}
                                            className="w-28 pl-8 pr-2 py-1.5 rounded border border-gray-600 bg-gray-800 text-sm text-white focus:outline-none focus:ring-2 focus:ring-purple-500"
                                            title="Preço unitário"
                                        />
                                    </div>

                                    <span className="w-24 text-right text-sm font-medium text-gray-300 whitespace-nowrap">
                                        {formatCurrency((parseFloat(p.price) || 0) * (parseFloat(p.quantity) || 0))}
                                    </span>

                                    <button
                                        type="button"
                                        onClick={() => handleRemoveProduct(p.product_id)}
                                        className="shrink-0 size-8 flex items-center justify-center rounded-lg bg-red-500/10 text-red-400 hover:bg-red-500/20 transition-colors"
                                        aria-label="Remover produto"
                                    >
                                        <TrashIcon className="size-4" />
                                    </button>
                                </li>
                            ))}
                        </ul>
                    ) : (
                        <p className="text-xs text-gray-500 px-1">Nenhum produto adicionado.</p>
                    )}
                </div>
            </div>

            <div className="space-y-6 lg:sticky lg:top-6 self-start">
                <div className="p-5 rounded-lg border border-purple-500/20 bg-gray-800/30 space-y-3">
                    <h3 className={labelClass}>
                        <ReceiptPercentIcon className="size-4 mr-2 text-purple-400" />
                        Resumo · {itemCount} {itemCount === 1 ? 'item' : 'itens'}
                    </h3>
                    <div className="space-y-1.5 text-sm">
                        <div className="flex justify-between text-gray-400">
                            <span>Serviços</span>
                            <span className="text-gray-300">{formatCurrency(subtotalServices)}</span>
                        </div>
                        <div className="flex justify-between text-gray-400">
                            <span>Produtos</span>
                            <span className="text-gray-300">{formatCurrency(subtotalProducts)}</span>
                        </div>
                    </div>
                    <div className="h-px bg-gray-700" />
                    <div className="flex items-baseline justify-between">
                        <span className="text-sm font-medium text-gray-300">Total</span>
                        <span className="text-2xl font-bold text-white">{formatCurrency(totalPrice)}</span>
                    </div>
                </div>

                <div className="space-y-2">
                    <label className={labelClass}>
                        <CalendarIcon className="size-4 mr-2 text-purple-400" />
                        Data/Hora Agendada *
                    </label>
                    <input
                        type="datetime-local"
                        required
                        value={scheduledAt}
                        onChange={(e) => setScheduledAt(e.target.value)}
                        className={inputClass}
                    />
                </div>

                <div className="space-y-2">
                    <label className={labelClass}>
                        <Bars3BottomLeftIcon className="size-4 mr-2 text-purple-400" />
                        Observações
                    </label>
                    <textarea
                        rows={3}
                        value={notes}
                        onChange={(e) => setNotes(e.target.value)}
                        className={inputClass}
                        placeholder="Observações opcionais..."
                    />
                </div>

                <button
                    type="submit"
                    disabled={loading || !canSubmit}
                    className="w-full py-3 px-4 bg-gradient-to-r from-purple-600 to-pink-600 hover:from-purple-700 hover:to-pink-700 text-white font-semibold rounded-lg shadow-lg transition-all duration-300 transform hover:scale-105 focus:outline-none focus:ring-2 focus:ring-purple-500 focus:ring-offset-2 focus:ring-offset-gray-900 disabled:opacity-50 disabled:cursor-not-allowed disabled:transform-none"
                >
                    {loading ? (
                        <div className="flex items-center justify-center"><ArrowPathIcon className="size-4 mr-2 animate-spin" />Registrando...</div>
                    ) : (
                        <div className="flex items-center justify-center"><RocketLaunchIcon className="size-4 mr-2" />Registrar Venda</div>
                    )}
                </button>
                {!canSubmit && !error && (
                    <p className="text-xs text-gray-500 text-center">Selecione um cliente e adicione ao menos um item para continuar.</p>
                )}

                <button
                    type="button"
                    onClick={() => navigate('/dashboard/vendas')}
                    className="w-full py-2.5 px-4 bg-transparent border border-gray-600 hover:border-gray-500 text-gray-300 hover:text-white rounded-lg font-medium transition-colors"
                >
                    Cancelar
                </button>
            </div>
        </form>
    );
}

export default SaleForm;
