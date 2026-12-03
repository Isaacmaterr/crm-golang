import { Link } from 'react-router-dom';
import { PlusIcon } from '@heroicons/react/24/outline';

function PageHeader({ actionLabel, actionTo, onAction }) {
    const className = "inline-flex items-center gap-1.5 rounded-md bg-indigo-500 px-3.5 py-2 text-sm font-semibold text-white shadow-sm hover:bg-indigo-400 transition-colors";
    const content = (
        <>
            <PlusIcon className="size-4" />
            {actionLabel}
        </>
    );

    return (
        <div className="flex items-center justify-between mb-4">
            {actionTo ? (
                <Link to={actionTo} className={className}>{content}</Link>
            ) : (
                <button type="button" onClick={onAction} className={className}>{content}</button>
            )}
        </div>
    );
}

export default PageHeader;
