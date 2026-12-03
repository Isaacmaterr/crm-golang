import React, { useEffect, useState } from 'react';
import api from '../../Service/api';
import { useNavigate, useParams } from 'react-router-dom';
import {
    UserIcon, WrenchScrewdriverIcon, CubeIcon, ReceiptPercentIcon,
    CurrencyDollarIcon, CalendarIcon, Bars3BottomLeftIcon,
    ArrowPathIcon, RocketLaunchIcon, ExclamationTriangleIcon,
} from '@heroicons/react/24/outline';

const inputClass = "w-full px-4 py-3 bg-gray-800/50 border border-purple-500/30 rounded-lg text-white placeholder-gray-500 focus:outline-none focus:ring-2 focus:ring-purple-500 focus:border-transparent transition-all duration-300";
const labelClass = "flex items-center text-sm font-medium text-gray-300";

const STATUS_OPTIONS = [
    { value: 'scheduled', label: 'Agendado', text: 'text-blue-300', bg: 'bg-blue-400/15', border: 'border-blue-400/40' },
    { value: 'in_progress', label: 'Em andamento', text: 'text-yellow-300', bg: 'bg-yellow-400/15', border: 'border-yellow-400/40' },
    { value: 'completed', label: 'Concluído', text: 'text-green-300', bg: 'bg-green-400/15', border: 'border-green-400/40' },
    { value: 'cancelled', label: 'Cancelado', text: 'text-red-300', bg: 'bg-red-400/15', border: 'border-red-400/40' },
];

const PAYMENT_OPTIONS = [
    { value: 'pending', label: 'Pendente', text: 'text-yellow-300', bg: 'bg-yellow-400/15', border: 'border-yellow-400/40' },
    { value: 'paid', label: 'Pago', text: 'text-green-300', bg: 'bg-green-400/15', border: 'border-green-400/40' },
    { value: 'cancelled', label: 'Cancelado', text: 'text-red-300', bg: 'bg-red-400/15', border: 'border-red-400/40' },
];

const formatCurrency = (value) =>
    new Intl.NumberFormat('pt-BR', { style: 'currency', currency: 'BRL' }).format(value || 0);

const initials = (name = '') => {
    const parts = name.trim().split(/\s+/);
    const first = parts[0]?.[0] || '';
    const last = parts.length > 1 ? parts[parts.length - 1][0] : '';
    return (first + last).toUpperCase();
};

function PillGroup({ options, value, onChange }) {
    return (
        <div className="flex flex-wrap gap-2">
            {options.map((o) => {
                const active = value === o.value;
                return (
                    <button
                        key={o.value}
                        type="button"
                        onClick={() => onChange(o.value)}
                        className={`px-3.5 py-1.5 rounded-full text-sm font-semibold border transition-colors ${
                            active ? `${o.bg} ${o.border} ${o.text}` : 'bg-gray-800/50 border-gray-600 text-gray-400 hover:border-gray-500'
                        }`}
                    >
                        {o.label}
                    </button>
                );
            })}
        </div>
    );
}

function SaleFormEdit() {
    const { id } = useParams();
    const navigate = useNavigate();
    const [loading, setLoading] = useState(false);
    const [fetching, setFetching] = useState(true);
    const [error, setError] = useState('');
    const [form, setForm] = useState({
        status: 'scheduled',
        payment_status: 'pending',
        total_price: '',
        completed_at: '',
        notes: '',
    });
    const [saleInfo, setSaleInfo] = useState(null);
    const [clients, setClients] = useState({});

    useEffect(() => {
        const loadClients = async () => {
            try {
                const clientsRes = await api.post('/logado/client/list', { page: 1, page_size: 1000 });
                const map = {};
                (clientsRes.data.clients || []).forEach((c) => { map[c.id] = c; });
                setClients(map);
            } catch (error) {
                console.error('Erro ao buscar clientes:', error);
            }
        };
        loadClients();
    }, []);

    useEffect(() => {
        api.get('/logado/sale/get/' + id)
            .then((res) => {
                const s = res.data.sale;
                setSaleInfo(s);
                const completedAt = s.completed_at && s.completed_at !== '0001-01-01T00:00:00Z'
                    ? s.completed_at.slice(0, 16)
                    : '';
                setForm({
                    status: s.status || 'scheduled',
                    payment_status: s.payment_status || 'pending',
                    total_price: s.total_price?.toString() || '',
                    completed_at: completedAt,
                    notes: s.notes || '',
                });
            })
            .catch(() => setError('Venda não encontrada.'))
            .finally(() => setFetching(false));
    }, [id]);

    const handleChange = (e) => {
        setForm({ ...form, [e.target.name]: e.target.value });
    };

    const handleSubmit = async (e) => {
        e.preventDefault();
        setError('');
        setLoading(true);
        try {
            await api.post('/logado/sale/updated/' + id, {
                status: form.status,
                payment_status: form.payment_status,
                total_price: parseFloat(form.total_price),
                completed_at: form.completed_at || '',
                notes: form.notes,
            });
            navigate('/dashboard/vendas');
        } catch (err) {
            setError(err.response?.data?.error || 'Erro ao atualizar venda.');
        } finally {
            setLoading(false);
        }
    };

    if (fetching) {
        return <div className="text-center py-10 text-gray-400">Carregando...</div>;
    }

    const client = saleInfo ? clients[saleInfo.client_id] : null;
    const serviceRows = saleInfo?.services || [];
    const productRows = saleInfo?.products || [];
    const subtotalServices = serviceRows.reduce((sum, s) => sum + (parseFloat(s.price) || 0), 0);
    const subtotalProducts = productRows.reduce((sum, p) => sum + (parseFloat(p.price) || 0) * (parseFloat(p.quantity) || 0), 0);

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
                        Cliente
                    </label>
                    <div className="flex items-center gap-3 bg-purple-600/10 border border-purple-500/30 rounded-lg px-4 py-3">
                        <div className="shrink-0 w-10 h-10 rounded-full bg-gradient-to-br from-purple-600 to-pink-600 flex items-center justify-center text-white font-bold text-sm">
                            {initials(client?.name || '#' + saleInfo?.client_id)}
                        </div>
                        <div className="min-w-0">
                            <div className="text-white font-medium truncate">{client?.name || `Cliente #${saleInfo?.client_id}`}</div>
                            {client && (
                                <div className="text-gray-400 text-xs truncate">{client.email}{client.phone ? ` · ${client.phone}` : ''}</div>
                            )}
                        </div>
                    </div>
                </div>

                <div className="space-y-3 p-4 rounded-lg border border-purple-500/20 bg-gray-800/30">
                    <h3 className={labelClass}>
                        <ReceiptPercentIcon className="size-4 mr-2 text-purple-400" />
                        Itens da venda · {serviceRows.length + productRows.length}
                    </h3>

                    {serviceRows.length === 0 && productRows.length === 0 ? (
                        <p className="text-xs text-gray-500 px-1">Nenhum item registrado nesta venda.</p>
                    ) : (
                        <ul className="divide-y divide-gray-700/60 rounded-lg border border-gray-700 overflow-hidden">
                            {serviceRows.map((s) => (
                                <li key={'s-' + s.service_id} className="flex items-center gap-3 px-3 py-2.5 bg-gray-900/30">
                                    <WrenchScrewdriverIcon className="size-4 text-purple-400 shrink-0" />
                                    <span className="flex-1 text-sm text-white truncate">{s.name}</span>
                                    <span className="text-xs px-2 py-0.5 rounded-full bg-pink-400/10 text-pink-300 border border-pink-400/30">Serviço</span>
                                    <span className="w-24 text-right text-sm font-medium text-gray-300">{formatCurrency(s.price)}</span>
                                </li>
                            ))}
                            {productRows.map((p) => (
                                <li key={'p-' + p.product_id} className="flex items-center gap-3 px-3 py-2.5 bg-gray-900/30">
                                    <CubeIcon className="size-4 text-purple-400 shrink-0" />
                                    <span className="flex-1 text-sm text-white truncate">{p.name}</span>
                                    <span className="text-xs px-2 py-0.5 rounded-full bg-indigo-400/10 text-indigo-300 border border-indigo-400/30">Produto</span>
                                    <span className="text-xs text-gray-500">x{p.quantity}</span>
                                    <span className="w-24 text-right text-sm font-medium text-gray-300">{formatCurrency(p.price * p.quantity)}</span>
                                </li>
                            ))}
                        </ul>
                    )}

                    {saleInfo?.scheduled_at && saleInfo.scheduled_at !== '0001-01-01T00:00:00Z' && (
                        <p className="text-xs text-gray-500 px-1 flex items-center gap-1.5">
                            <CalendarIcon className="size-3.5" />
                            Agendado para {new Date(saleInfo.scheduled_at).toLocaleString('pt-BR')}
                        </p>
                    )}
                </div>
            </div>

            <div className="space-y-6 lg:sticky lg:top-6 self-start">
                <div className="p-5 rounded-lg border border-purple-500/20 bg-gray-800/30 space-y-3">
                    <h3 className={labelClass}>
                        <ReceiptPercentIcon className="size-4 mr-2 text-purple-400" />
                        Resumo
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
                    <label className={labelClass}>
                        <CurrencyDollarIcon className="size-4 mr-2 text-purple-400" />
                        Valor Total *
                    </label>
                    <input
                        type="number"
                        name="total_price"
                        min="0"
                        step="0.01"
                        required
                        value={form.total_price}
                        onChange={handleChange}
                        className={inputClass}
                    />
                </div>

                <div className="space-y-4 p-4 rounded-lg border border-purple-500/20 bg-gray-800/30">
                    <div className="space-y-2">
                        <h3 className={labelClass}>Status da venda *</h3>
                        <PillGroup options={STATUS_OPTIONS} value={form.status} onChange={(v) => setForm((prev) => ({ ...prev, status: v }))} />
                    </div>
                    <div className="space-y-2">
                        <h3 className={labelClass}>Pagamento *</h3>
                        <PillGroup options={PAYMENT_OPTIONS} value={form.payment_status} onChange={(v) => setForm((prev) => ({ ...prev, payment_status: v }))} />
                    </div>
                </div>

                {form.status === 'completed' && (
                    <div className="space-y-2">
                        <label className={labelClass}>
                            <CalendarIcon className="size-4 mr-2 text-purple-400" />
                            Data/Hora de Conclusão
                        </label>
                        <input
                            type="datetime-local"
                            name="completed_at"
                            value={form.completed_at}
                            onChange={handleChange}
                            className={inputClass}
                        />
                    </div>
                )}

                <div className="space-y-2">
                    <label className={labelClass}>
                        <Bars3BottomLeftIcon className="size-4 mr-2 text-purple-400" />
                        Observações
                    </label>
                    <textarea
                        name="notes"
                        rows={3}
                        value={form.notes}
                        onChange={handleChange}
                        className={inputClass}
                        placeholder="Observações opcionais..."
                    />
                </div>

                <button
                    type="submit"
                    disabled={loading}
                    className="w-full py-3 px-4 bg-gradient-to-r from-purple-600 to-pink-600 hover:from-purple-700 hover:to-pink-700 text-white font-semibold rounded-lg shadow-lg transition-all duration-300 transform hover:scale-105 focus:outline-none focus:ring-2 focus:ring-purple-500 focus:ring-offset-2 focus:ring-offset-gray-900 disabled:opacity-50 disabled:cursor-not-allowed disabled:transform-none"
                >
                    {loading ? (
                        <div className="flex items-center justify-center"><ArrowPathIcon className="size-4 mr-2 animate-spin" />Salvando...</div>
                    ) : (
                        <div className="flex items-center justify-center"><RocketLaunchIcon className="size-4 mr-2" />Salvar Alterações</div>
                    )}
                </button>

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

export default SaleFormEdit;
