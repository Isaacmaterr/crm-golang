import React, { useCallback, useEffect, useState } from 'react';
import api from '../../Service/api';
import { useNavigate } from 'react-router-dom';
import PageHeader from '../../Component/PageHeader';
import Pagination from '../../Component/Pagination';
import { EditButton, DeleteButton } from '../../Component/TableActions';
import { CubeIcon } from '@heroicons/react/24/outline';

function ProductList() {
    const [list, setList] = useState([]);
    const [page, setPage] = useState(1);
    const [totalPages, setTotalPages] = useState(1);
    const navigate = useNavigate();

    const getList = useCallback(async (selected) => {
        try {
            const response = await api.post('/logado/product/list', {
                page: selected,
                page_size: 10,
            });
            setTotalPages(response.data.total);
            setList(response.data.products || []);
        } catch (error) {
            console.error('Erro ao buscar produtos:', error);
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
        if (!window.confirm('Deseja realmente excluir este produto?')) return;
        try {
            await api.delete('/logado/product/delete/' + id);
            getList(page);
        } catch (error) {
            console.error('Erro ao excluir produto:', error);
        }
    };

    return (
        <>
            <PageHeader actionLabel="Cadastrar" onAction={() => navigate('/dashboard/produtos/cadastro')} />
            <div className="overflow-x-auto rounded-xl border border-gray-700 bg-gray-800/40 shadow-sm">
                <table className="min-w-full divide-y divide-gray-700">
                    <thead>
                        <tr className="*:px-3 *:py-3 *:text-left *:text-xs *:font-semibold *:uppercase *:tracking-wide *:text-gray-400 *:whitespace-nowrap">
                            <th>ID</th>
                            <th>Nome</th>
                            <th>Categoria</th>
                            <th>Custo Unit.</th>
                            <th>Estoque</th>
                            <th>Status</th>
                            <th>Ações</th>
                        </tr>
                    </thead>
                    <tbody className="divide-y divide-gray-700/60">
                        {list.length === 0 && (
                            <tr>
                                <td colSpan={7} className="px-3 py-10 text-center text-sm text-gray-500">
                                    <div className="flex flex-col items-center gap-2">
                                        <CubeIcon className="size-8 text-gray-600" />
                                        Nenhum produto encontrado.
                                    </div>
                                </td>
                            </tr>
                        )}
                        {list.map((item) => (
                            <tr key={item.id} className="hover:bg-white/5 transition-colors">
                                <td className="px-3 py-3 text-sm text-gray-400 whitespace-nowrap">{item.id}</td>
                                <td className="px-3 py-3 text-sm font-medium text-white whitespace-nowrap">{item.name}</td>
                                <td className="px-3 py-3 text-sm text-gray-300 whitespace-nowrap">{item.category}</td>
                                <td className="px-3 py-3 text-sm text-gray-300 whitespace-nowrap">R$ {Number(item.unit_cost).toFixed(2)}</td>
                                <td className="px-3 py-3 text-sm text-gray-300 whitespace-nowrap">{item.stock_quantity}</td>
                                <td className="px-3 py-3 whitespace-nowrap">
                                    <span className={`inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-medium ring-1 ring-inset ${item.active
                                        ? 'bg-green-400/10 text-green-300 ring-green-400/20'
                                        : 'bg-gray-400/10 text-gray-400 ring-gray-400/20'
                                        }`}>
                                        {item.active ? 'Ativo' : 'Inativo'}
                                    </span>
                                </td>
                                <td className="px-3 py-3 whitespace-nowrap">
                                    <div className="flex items-center gap-1">
                                        <EditButton to={'/dashboard/produtos/editar/' + item.id} />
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

export default ProductList;
