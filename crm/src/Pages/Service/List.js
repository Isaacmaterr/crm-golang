import React, { useCallback, useEffect, useState } from 'react';
import api from '../../Service/api';
import { Link, useNavigate } from 'react-router-dom';

function ServiceList() {
    const [list, setList] = useState([]);
    const [page, setPage] = useState(1);
    const [totalPages, setTotalPages] = useState(1);
    const navigate = useNavigate();

    const getList = useCallback(async (selected) => {
        try {
            const response = await api.post('/logado/service/list', {
                page: selected,
                page_size: 10,
            });
            setTotalPages(response.data.total);
            setList(response.data.services || []);
        } catch (error) {
            console.error('Erro ao buscar serviços:', error);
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
        if (!window.confirm('Deseja realmente excluir este serviço?')) return;
        try {
            await api.delete('/logado/service/delete/' + id);
            getList(page);
        } catch (error) {
            console.error('Erro ao excluir serviço:', error);
        }
    };

    const renderPageNumbers = () => {
        const pages = [];
        for (let i = 1; i <= totalPages; i++) {
            pages.push(
                <button
                    key={i}
                    onClick={() => handlePageChange(i)}
                    className={`px-3 py-2 rounded ${page === i
                        ? 'bg-blue-500 text-white'
                        : 'bg-gray-200 hover:bg-gray-300 text-gray-700'
                        }`}
                >
                    {i}
                </button>
            );
        }
        return pages;
    };

    return (
        <>
            <div className="mx-auto max-w-7xl px-4 py-6 sm:px-6 lg:px-8">
                <div className="flex items-center justify-between">
                    <button
                        onClick={() => navigate('/dashboard/servicos/cadastro')}
                        className="bg-green-500 hover:bg-green-600 text-white py-2 px-4 rounded"
                    >
                        Cadastrar
                    </button>
                </div>
            </div>
            <div className="overflow-x-auto rounded border border-gray-300 shadow-sm dark:border-gray-600">
                <table className="min-w-full divide-y-2 divide-gray-200 dark:divide-gray-700">
                    <thead className="ltr:text-left rtl:text-right">
                        <tr className="*:font-medium *:text-gray-900 dark:*:text-white">
                            <th className="px-3 py-2 whitespace-nowrap">ID</th>
                            <th className="px-3 py-2 whitespace-nowrap">Nome</th>
                            <th className="px-3 py-2 whitespace-nowrap">Categoria</th>
                            <th className="px-3 py-2 whitespace-nowrap">Preço Base</th>
                            <th className="px-3 py-2 whitespace-nowrap">Duração (min)</th>
                            <th className="px-3 py-2 whitespace-nowrap">Status</th>
                            <th className="px-3 py-2 whitespace-nowrap">Ações</th>
                        </tr>
                    </thead>
                    <tbody className="divide-y divide-gray-200 dark:divide-gray-700">
                        {list.map((item) => (
                            <tr key={item.id} className="*:text-gray-900 *:first:font-medium dark:*:text-white">
                                <td className="px-3 py-2 whitespace-nowrap">{item.id}</td>
                                <td className="px-3 py-2 whitespace-nowrap">{item.name}</td>
                                <td className="px-3 py-2 whitespace-nowrap">{item.category}</td>
                                <td className="px-3 py-2 whitespace-nowrap">R$ {Number(item.base_price).toFixed(2)}</td>
                                <td className="px-3 py-2 whitespace-nowrap">{item.duration_minutes}</td>
                                <td className="px-3 py-2 whitespace-nowrap">{item.active ? 'Ativo' : 'Inativo'}</td>
                                <td className="px-3 py-2 whitespace-nowrap flex gap-2">
                                    <Link to={'/dashboard/servicos/editar/' + item.id}>
                                        <button className="bg-blue-500 hover:bg-blue-600 text-white px-3 py-1 rounded text-sm transition-colors">
                                            Editar
                                        </button>
                                    </Link>
                                    <button
                                        onClick={() => handleDelete(item.id)}
                                        className="bg-red-500 hover:bg-red-600 text-white px-3 py-1 rounded text-sm transition-colors"
                                    >
                                        Excluir
                                    </button>
                                </td>
                            </tr>
                        ))}
                    </tbody>
                </table>
                <div className="flex items-center justify-center space-x-2 mt-6">
                    <button
                        onClick={() => handlePageChange(page - 1)}
                        disabled={page === 1}
                        className="px-3 py-2 rounded bg-gray-200 hover:bg-gray-300 text-gray-700 disabled:bg-gray-100 disabled:text-gray-400"
                    >
                        Anterior
                    </button>
                    {renderPageNumbers()}
                    <button
                        onClick={() => handlePageChange(page + 1)}
                        disabled={page === totalPages}
                        className="px-3 py-2 rounded bg-gray-200 hover:bg-gray-300 text-gray-700 disabled:bg-gray-100 disabled:text-gray-400"
                    >
                        Próxima
                    </button>
                </div>
                <div className="text-center mt-2 text-gray-600">
                    Página {page} de {totalPages}
                </div>
            </div>
        </>
    );
}

export default ServiceList;
