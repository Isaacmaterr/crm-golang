import { ChevronLeftIcon, ChevronRightIcon } from '@heroicons/react/24/outline';

function classNames(...classes) {
    return classes.filter(Boolean).join(' ');
}

function Pagination({ page, totalPages, onPageChange }) {
    if (totalPages <= 1) return null;

    const pages = Array.from({ length: totalPages }, (_, i) => i + 1);

    return (
        <div className="flex flex-col items-center gap-2 py-4">
            <div className="flex flex-wrap items-center justify-center gap-1">
                <button
                    type="button"
                    onClick={() => onPageChange(page - 1)}
                    disabled={page === 1}
                    className="inline-flex items-center gap-1 rounded-md px-2.5 py-1.5 text-sm font-medium text-gray-300 hover:bg-white/5 hover:text-white disabled:opacity-40 disabled:hover:bg-transparent transition-colors"
                >
                    <ChevronLeftIcon className="size-4" />
                    Anterior
                </button>
                {pages.map((p) => (
                    <button
                        key={p}
                        type="button"
                        onClick={() => onPageChange(p)}
                        className={classNames(
                            'min-w-9 rounded-md px-2.5 py-1.5 text-sm font-medium transition-colors',
                            p === page
                                ? 'bg-indigo-500 text-white'
                                : 'text-gray-300 hover:bg-white/5 hover:text-white',
                        )}
                    >
                        {p}
                    </button>
                ))}
                <button
                    type="button"
                    onClick={() => onPageChange(page + 1)}
                    disabled={page === totalPages}
                    className="inline-flex items-center gap-1 rounded-md px-2.5 py-1.5 text-sm font-medium text-gray-300 hover:bg-white/5 hover:text-white disabled:opacity-40 disabled:hover:bg-transparent transition-colors"
                >
                    Próxima
                    <ChevronRightIcon className="size-4" />
                </button>
            </div>
            <p className="text-xs text-gray-500">Página {page} de {totalPages}</p>
        </div>
    );
}

export default Pagination;
