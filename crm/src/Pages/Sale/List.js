import React, { useCallback, useEffect, useState } from 'react';
import api from '../../Service/api';
import { useNavigate } from 'react-router-dom';
import PageHeader from '../../Component/PageHeader';
import Pagination from '../../Component/Pagination';
import { EditButton, DeleteButton } from '../../Component/TableActions';
import { ShoppingCartIcon } from '@heroicons/react/24/outline';

const STATUS_LABELS = {
    scheduled: { label: 'Agendado', color: 'bg-blue-400/10 text-blue-300 ring-blue-400/20' },
    in_progress: { label: 'Em andamento', color: 'bg-yellow-400/10 text-yellow-300 ring-yellow-400/20' },
    completed: { label: 'Concluído', color: 'bg-green-400/10 text-green-300 ring-green-400/20' },
    cancelled: { label: 'Cancelado', color: 'bg-red-400/10 text-red-300 ring-red-400/20' },
};

const PAYMENT_LABELS = {
    pending: { label: 'Pendente', color: 'bg-yellow-400/10 text-yellow-300 ring-yellow-400/20' },
    paid: { label: 'Pago', color: 'bg-green-400/10 text-green-300 ring-green-400/20' },
    cancelled: { label: 'Cancelado', color: 'bg-red-400/10 text-red-300 ring-red-400/20' },
};

function StatusBadge({ value, map }) {
    const entry = map[value] || { label: value, color: 'bg-gray-400/10 text-gray-400 ring-gray-400/20' };
    return (
        <span className={`inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-medium ring-1 ring-inset ${entry.color}`}>
            {entry.label}
        </span>
    );
}

function SaleList() {
    const [list, setList] = useState([]);
    const [page, setPage] = useState(1);
    const [totalPages, setTotalPages] = useState(1);
    const [clientNames, setClientNames] = useState({});
    const navigate = useNavigate();

    const getList = useCallback(async (selected) => {
        try {
            const response = await api.post('/logado/sale/list', {
                page: selected,
                page_size: 10,
            });
            setTotalPages(response.data.total || 1);
            setList(response.data.sales || []);
        } catch (error) {
            console.error('Erro ao buscar vendas:', error);
        }
    }, []);

    useEffect(() => {
        const loadNames = async () => {
            try {
                const clientsRes = await api.post('/logado/client/list', { page: 1, page_size: 1000 });
                const clientMap = {};
                (clientsRes.data.clients || []).forEach((c) => { clientMap[c.id] = c.name; });
                setClientNames(clientMap);
            } catch (error) {
                console.error('Erro ao buscar nomes de clientes:', error);
            }
        };
        loadNames();
    }, []);

    useEffect(() => {
        getList(1);
    }, [getList]);

    const handlePageChange = (newPage) => {
        if (newPage > 0 && newPage <= totalPages) {
            setPage(newPage);
            getList(newPage);
        }
    };

    const handleDelete = async (id) => {
        if (!window.confirm('Deseja realmente excluir esta venda?')) return;
        try {
            await api.delete('/logado/sale/delete/' + id);
            getList(page);
        } catch (error) {
            console.error('Erro ao excluir venda:', error);
        }
    };

    const formatDate = (dateStr) => {
        if (!dateStr || dateStr === '0001-01-01T00:00:00Z') return '—';
        try {
            return new Date(dateStr).toLocaleDateString('pt-BR');
        } catch {
            return dateStr;
        }
    };

    const formatCurrency = (value) =>
        new Intl.NumberFormat('pt-BR', { style: 'currency', currency: 'BRL' }).format(value || 0);

    const renderItems = (item) => {
        const serviceNames = (item.services || []).map((s) => s.name).filter(Boolean);
        const productNames = (item.products || []).map((p) => p.name).filter(Boolean);
        const names = [...serviceNames, ...productNames];
        if (names.length === 0) return '—';
        return names.join(', ');
    };

    return (
        <>
            <PageHeader actionLabel="Nova Venda" onAction={() => navigate('/dashboard/vendas/cadastro')} />
            <div className="overflow-x-auto rounded-xl border border-gray-700 bg-gray-800/40 shadow-sm">
                <table className="min-w-full divide-y divide-gray-700">
                    <thead>
                        <tr className="*:px-3 *:py-3 *:text-left *:text-xs *:font-semibold *:uppercase *:tracking-wide *:text-gray-400 *:whitespace-nowrap">
                            <th>ID</th>
                            <th>Cliente</th>
                            <th>Itens</th>
                            <th>Status</th>
                            <th>Pagamento</th>
                            <th>Total</th>
                            <th>Agendado</th>
                            <th>Ações</th>
                        </tr>
                    </thead>
                    <tbody className="divide-y divide-gray-700/60">
                        {list.length === 0 && (
                            <tr>
                                <td colSpan={8} className="px-3 py-10 text-center text-sm text-gray-500">
                                    <div className="flex flex-col items-center gap-2">
                                        <ShoppingCartIcon className="size-8 text-gray-600" />
                                        Nenhuma venda encontrada.
                                    </div>
                                </td>
                            </tr>
                        )}
                        {list.map((item) => (
                            <tr key={item.id} className="hover:bg-white/5 transition-colors">
                                <td className="px-3 py-3 text-sm text-gray-400 whitespace-nowrap">{item.id}</td>
                                <td className="px-3 py-3 text-sm font-medium text-white whitespace-nowrap">{clientNames[item.client_id] || '#' + item.client_id}</td>
                                <td className="px-3 py-3 text-sm text-gray-300 max-w-xs truncate" title={renderItems(item)}>{renderItems(item)}</td>
                                <td className="px-3 py-3 whitespace-nowrap">
                                    <StatusBadge value={item.status} map={STATUS_LABELS} />
                                </td>
                                <td className="px-3 py-3 whitespace-nowrap">
                                    <StatusBadge value={item.payment_status} map={PAYMENT_LABELS} />
                                </td>
                                <td className="px-3 py-3 text-sm text-gray-300 whitespace-nowrap">{formatCurrency(item.total_price)}</td>
                                <td className="px-3 py-3 text-sm text-gray-300 whitespace-nowrap">{formatDate(item.scheduled_at)}</td>
                                <td className="px-3 py-3 whitespace-nowrap">
                                    <div className="flex items-center gap-1">
                                        <EditButton onClick={() => navigate('/dashboard/vendas/editar/' + item.id)} />
                                        <DeleteButton onClick={() => handleDelete(item.id)} />
                                    </div>
                                </td>
                            </tr>
                        ))}
                    </tbody>
                </table>
                <Pagination page={page} totalPages={totalPages} onPageChange={handlePageChange} />
            </div>
        </>
    );
}

export default SaleList;
