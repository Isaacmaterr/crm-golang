import { Link } from 'react-router-dom';
import { PencilSquareIcon, TrashIcon } from '@heroicons/react/24/outline';

export function EditButton({ to, onClick }) {
    const className = "inline-flex items-center justify-center rounded-md p-2 text-indigo-300 hover:bg-indigo-500/10 hover:text-indigo-200 transition-colors";
    if (to) {
        return (
            <Link to={to} title="Editar" className={className}>
                <PencilSquareIcon className="size-4" />
            </Link>
        );
    }
    return (
        <button type="button" onClick={onClick} title="Editar" className={className}>
            <PencilSquareIcon className="size-4" />
        </button>
    );
}

export function DeleteButton({ onClick }) {
    return (
        <button
            type="button"
            onClick={onClick}
            title="Excluir"
            className="inline-flex items-center justify-center rounded-md p-2 text-red-400 hover:bg-red-500/10 hover:text-red-300 transition-colors"
        >
            <TrashIcon className="size-4" />
        </button>
    );
}
