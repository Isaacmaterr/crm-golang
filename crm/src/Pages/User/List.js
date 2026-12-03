import React, { useCallback, useEffect, useState } from 'react';
import api from '../../Service/api';
import { useNavigate } from 'react-router-dom';
import PageHeader from '../../Component/PageHeader';
import Pagination from '../../Component/Pagination';
import { EditButton } from '../../Component/TableActions';
import { UsersIcon } from '@heroicons/react/24/outline';

function List() {
    const [listUsers, setListUsers] = useState([]);
    const [page, setPage] = useState(1);
    const [totalPages, setTotalPages] = useState(1);
    const navigate = useNavigate();

    const getList = useCallback(async (selected) => {
        try {
            const response = await api.post('/logado/user/list', {
                page: selected,
                page_size: 10,
            });
            setTotalPages(Math.ceil(response.data.total / 10));
            setListUsers(response.data.users);
        } catch (error) {
            console.error('Error fetching users:', error);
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

    return (
        <>
            <PageHeader actionLabel="Cadastrar" onAction={() => navigate('/dashboard/cadastro')} />
            <div className="overflow-x-auto rounded-xl border border-gray-700 bg-gray-800/40 shadow-sm">
                <table className="min-w-full divide-y divide-gray-700">
                    <thead>
                        <tr className="*:px-3 *:py-3 *:text-left *:text-xs *:font-semibold *:uppercase *:tracking-wide *:text-gray-400 *:whitespace-nowrap">
                            <th>ID</th>
                            <th>Nome</th>
                            <th>Status</th>
                            <th>Ações</th>
                        </tr>
                    </thead>
                    <tbody className="divide-y divide-gray-700/60">
                        {(!listUsers || listUsers.length === 0) && (
                            <tr>
                                <td colSpan={4} className="px-3 py-10 text-center text-sm text-gray-500">
                                    <div className="flex flex-col items-center gap-2">
                                        <UsersIcon className="size-8 text-gray-600" />
                                        Nenhum usuário encontrado.
                                    </div>
                                </td>
                            </tr>
                        )}
                        {(listUsers || []).map((item) => (
                            <tr key={item.id} className="hover:bg-white/5 transition-colors">
                                <td className="px-3 py-3 text-sm text-gray-400 whitespace-nowrap">{item.id}</td>
                                <td className="px-3 py-3 text-sm font-medium text-white whitespace-nowrap">{item.nick}</td>
                                <td className="px-3 py-3 whitespace-nowrap">
                                    <span className={`inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-medium ring-1 ring-inset ${item.activated === 1
                                        ? 'bg-green-400/10 text-green-300 ring-green-400/20'
                                        : 'bg-gray-400/10 text-gray-400 ring-gray-400/20'
                                        }`}>
                                        {item.activated === 1 ? 'Ativo' : 'Inativo'}
                                    </span>
                                </td>
                                <td className="px-3 py-3 whitespace-nowrap">
                                    <div className="flex items-center gap-1">
                                        <EditButton to={'/dashboard/updated/' + item.id} />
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

export default List;
