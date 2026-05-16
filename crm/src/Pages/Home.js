import { Link } from 'react-router-dom';

const modules = [
    {
        name: 'Usuários',
        description: 'Gerencie os usuários do sistema.',
        href: '/dashboard/usuarios',
        icon: 'fa-users',
        color: 'from-indigo-600 to-indigo-800',
        border: 'border-indigo-500/30',
        ring: 'hover:ring-indigo-500',
    },
    {
        name: 'Clientes',
        description: 'Cadastre e gerencie sua base de clientes.',
        href: '/dashboard/clientes',
        icon: 'fa-user-tie',
        color: 'from-purple-600 to-purple-800',
        border: 'border-purple-500/30',
        ring: 'hover:ring-purple-500',
    },
    {
        name: 'Produtos',
        description: 'Controle de estoque, custos e categorias.',
        href: '/dashboard/produtos',
        icon: 'fa-box',
        color: 'from-pink-600 to-pink-800',
        border: 'border-pink-500/30',
        ring: 'hover:ring-pink-500',
    },
    {
        name: 'Serviços',
        description: 'Configure serviços e vincule produtos a eles.',
        href: '/dashboard/servicos',
        icon: 'fa-concierge-bell',
        color: 'from-emerald-600 to-emerald-800',
        border: 'border-emerald-500/30',
        ring: 'hover:ring-emerald-500',
    },
];

function Home() {
    return (
        <div className="space-y-8">
            <p className="text-gray-400 text-sm">Selecione um módulo para começar.</p>
            <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-6">
                {modules.map((mod) => (
                    <Link
                        key={mod.name}
                        to={mod.href}
                        className={`block rounded-xl bg-gray-800/50 border ${mod.border} p-6 ring-2 ring-transparent ${mod.ring} transition-all duration-300 hover:bg-gray-800/80 hover:scale-105`}
                    >
                        <div className={`inline-flex items-center justify-center w-12 h-12 rounded-lg bg-gradient-to-br ${mod.color} mb-4`}>
                            <i className={`fas ${mod.icon} text-white text-xl`}></i>
                        </div>
                        <h2 className="text-white font-semibold text-lg mb-1">{mod.name}</h2>
                        <p className="text-gray-400 text-sm">{mod.description}</p>
                    </Link>
                ))}
            </div>
        </div>
    );
}

export default Home;
