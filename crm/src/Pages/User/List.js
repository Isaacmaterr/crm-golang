import React, { useCallback, useEffect, useState } from 'react';
import api from '../../Service/api';
import { Link, useNavigate } from 'react-router-dom';
function List() {
    const [listUsers, setListUsers] = useState([]);
    const [page, setPage] = useState(1);
    const [totalPages, setTotalPages] = useState(1);
    const handlePageChange = (newPage) => {
        if (newPage > 0 && newPage <= totalPages) {
            setPage(newPage);
            getList(newPage);
        }
    };
    const getList = useCallback(async (selected) => {
        try {
            const response = await api.post('/logado/user/list', {
                "page": selected,
                "page_size": 10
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
    const navigate = useNavigate();
    const createdUser = () => {
        navigate('/dashboard/cadastro');
    }
    return (
        console.log(listUsers),
        <>
            <div className="mx-auto max-w-7xl px-4 py-6 sm:px-6 lg:px-8">
                <div className="flex items-center justify-between">
                    <button onClick={createdUser} className="bg-green-500 hover:bg-blue-700 text-white py-2 px-4 rounded">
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
                            <th className="px-3 py-2 whitespace-nowrap">Status</th>
                            <th className="px-3 py-2 whitespace-nowrap">Ações</th>
                        </tr>
                    </thead>

                    <tbody className="divide-y divide-gray-200 dark:divide-gray-700">
                        {listUsers.map((item) => (
                            <tr className="*:text-gray-900 *:first:font-medium dark:*:text-white">
                                <td className="px-3 py-2 whitespace-nowrap">{item.id}</td>
                                <td className="px-3 py-2 whitespace-nowrap">{item.nick}</td>
                                <td className="px-3 py-2 whitespace-nowrap">
                                    {item.activated === 1
                                        ? 'Ativo'
                                        : 'Inativo'
                                    }
                                </td>
                                <td className="px-3 py-2 whitespace-nowrap">
                                    <Link to={'/dashboard/updated/' + item.id}>
                                        <button className="bg-blue-500 hover:bg-blue-600 text-white px-3 py-1 rounded text-sm transition-colors">
                                            Editar
                                        </button>
                                    </Link>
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

                {/* Indicador de página atual */}
                <div className="text-center mt-2 text-gray-600">
                    Página {page} de {totalPages}
                </div>
            </div>

        </>
    );
}

export default List;
