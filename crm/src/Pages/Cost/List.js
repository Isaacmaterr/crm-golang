import React, { useCallback, useEffect, useState } from 'react';
import api from '../../Service/api';
import { useNavigate } from 'react-router-dom';
import PageHeader from '../../Component/PageHeader';
import Pagination from '../../Component/Pagination';
import { EditButton, DeleteButton } from '../../Component/TableActions';
import { BanknotesIcon, ExclamationTriangleIcon } from '@heroicons/react/24/outline';

const CATEGORY_LABELS = {
    fixed: 'Fixo',
    variable: 'Variável',
    other: 'Outro',
};

const STATUS_LABELS = {
    pending: 'Pendente',
    paid: 'Pago',
    cancelled: 'Cancelado',
};

const STATUS_BADGE = {
    pending: 'bg-yellow-400/10 text-yellow-300 ring-yellow-400/20',
    paid: 'bg-green-400/10 text-green-300 ring-green-400/20',
    cancelled: 'bg-red-400/10 text-red-300 ring-red-400/20',
};

function needsPaymentCheck(item) {
    if (!item.recurring || item.status !== 'paid' || !item.paid_at) return false;
    const paidAt = new Date(item.paid_at);
    if (isNaN(paidAt.getTime())) return false;
    const diffDays = (Date.now() - paidAt.getTime()) / (1000 * 60 * 60 * 24);
    return diffDays >= 30;
}

function CostList() {
    const [list, setList] = useState([]);
    const [page, setPage] = useState(1);
    const [totalPages, setTotalPages] = useState(1);
    const navigate = useNavigate();

    const getList = useCallback(async (selected) => {
        try {
            const response = await api.post('/logado/cost/list', {
                page: selected,
                page_size: 10,
            });
            setTotalPages(response.data.total);
            setList(response.data.costs || []);
        } catch (error) {
            console.error('Erro ao buscar custos:', error);
        }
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
        if (!window.confirm('Deseja realmente excluir este custo?')) return;
        try {
            await api.delete('/logado/cost/delete/' + id);
            getList(page);
        } catch (error) {
            console.error('Erro ao excluir custo:', error);
        }
    };

    return (
        <>
            <PageHeader actionLabel="Cadastrar" onAction={() => navigate('/dashboard/custos/cadastro')} />
            <div className="overflow-x-auto rounded-xl border border-gray-700 bg-gray-800/40 shadow-sm">
                <table className="min-w-full divide-y divide-gray-700">
                    <thead>
                        <tr className="*:px-3 *:py-3 *:text-left *:text-xs *:font-semibold *:uppercase *:tracking-wide *:text-gray-400 *:whitespace-nowrap">
                            <th>ID</th>
                            <th>Descrição</th>
                            <th>Categoria</th>
                            <th>Valor</th>
                            <th>Vencimento</th>
                            <th>Último Pagamento</th>
                            <th>Recorrente</th>
                            <th>Status</th>
                            <th>Ações</th>
                        </tr>
                    </thead>
                    <tbody className="divide-y divide-gray-700/60">
                        {list.length === 0 && (
                            <tr>
                                <td colSpan={9} className="px-3 py-10 text-center text-sm text-gray-500">
                                    <div className="flex flex-col items-center gap-2">
                                        <BanknotesIcon className="size-8 text-gray-600" />
                                        Nenhum custo encontrado.
                                    </div>
                                </td>
                            </tr>
                        )}
                        {list.map((item) => (
                            <tr key={item.id} className="hover:bg-white/5 transition-colors">
                                <td className="px-3 py-3 text-sm text-gray-400 whitespace-nowrap">{item.id}</td>
                                <td className="px-3 py-3 text-sm font-medium text-white whitespace-nowrap">{item.description}</td>
                                <td className="px-3 py-3 text-sm text-gray-300 whitespace-nowrap">{CATEGORY_LABELS[item.category] || item.category}</td>
                                <td className="px-3 py-3 text-sm text-gray-300 whitespace-nowrap">R$ {Number(item.amount).toFixed(2)}</td>
                                <td className="px-3 py-3 text-sm text-gray-300 whitespace-nowrap">{item.due_date ? item.due_date.substring(0, 10) : ''}</td>
                                <td className="px-3 py-3 text-sm text-gray-300 whitespace-nowrap">{item.paid_at ? item.paid_at.substring(0, 10) : '-'}</td>
                                <td className="px-3 py-3 text-sm text-gray-300 whitespace-nowrap">{item.recurring ? 'Sim' : 'Não'}</td>
                                <td className="px-3 py-3 whitespace-nowrap">
                                    <div className="flex items-center gap-2">
                                        <span className={`inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-medium ring-1 ring-inset ${STATUS_BADGE[item.status] || 'bg-gray-400/10 text-gray-400 ring-gray-400/20'}`}>
                                            {STATUS_LABELS[item.status] || item.status}
                                        </span>
                                        {needsPaymentCheck(item) && (
                                            <span
                                                title="Já passou 30 dias desde o último pagamento. Verifique se o pagamento recorrente foi renovado."
                                                className="inline-flex items-center gap-1 rounded-full px-2.5 py-0.5 text-xs font-medium bg-orange-400/10 text-orange-300 ring-1 ring-inset ring-orange-400/20"
                                            >
                                                <ExclamationTriangleIcon className="size-3.5" />
                                                Verificar pagamento
                                            </span>
                                        )}
                                    </div>
                                </td>
                                <td className="px-3 py-3 whitespace-nowrap">
                                    <div className="flex items-center gap-1">
                                        <EditButton to={'/dashboard/custos/editar/' + item.id} />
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

export default CostList;
