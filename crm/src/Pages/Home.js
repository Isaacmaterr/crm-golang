import { Link } from 'react-router-dom';
import {
    UsersIcon,
    IdentificationIcon,
    CubeIcon,
    WrenchScrewdriverIcon,
    ShoppingCartIcon,
    BanknotesIcon,
    ChatBubbleLeftRightIcon,
    Cog6ToothIcon,
} from '@heroicons/react/24/outline';

const modules = [
    {
        name: 'Usuários',
        description: 'Gerencie os usuários do sistema.',
        href: '/dashboard/usuarios',
        icon: UsersIcon,
        color: 'from-indigo-600 to-indigo-800',
        border: 'border-indigo-500/30',
        ring: 'hover:ring-indigo-500',
    },
    {
        name: 'Clientes',
        description: 'Cadastre e gerencie sua base de clientes.',
        href: '/dashboard/clientes',
        icon: IdentificationIcon,
        color: 'from-purple-600 to-purple-800',
        border: 'border-purple-500/30',
        ring: 'hover:ring-purple-500',
    },
    {
        name: 'Produtos',
        description: 'Controle de estoque, custos e categorias.',
        href: '/dashboard/produtos',
        icon: CubeIcon,
        color: 'from-pink-600 to-pink-800',
        border: 'border-pink-500/30',
        ring: 'hover:ring-pink-500',
    },
    {
        name: 'Serviços',
        description: 'Configure serviços e vincule produtos a eles.',
        href: '/dashboard/servicos',
        icon: WrenchScrewdriverIcon,
        color: 'from-emerald-600 to-emerald-800',
        border: 'border-emerald-500/30',
        ring: 'hover:ring-emerald-500',
    },
    {
        name: 'Vendas',
        description: 'Registre atendimentos e acompanhe pagamentos.',
        href: '/dashboard/vendas',
        icon: ShoppingCartIcon,
        color: 'from-sky-600 to-sky-800',
        border: 'border-sky-500/30',
        ring: 'hover:ring-sky-500',
    },
    {
        name: 'Custos',
        description: 'Controle despesas fixas, variáveis e recorrentes.',
        href: '/dashboard/custos',
        icon: BanknotesIcon,
        color: 'from-amber-600 to-amber-800',
        border: 'border-amber-500/30',
        ring: 'hover:ring-amber-500',
    },
    {
        name: 'Agente Financeiro',
        description: 'Converse com a IA sobre preços e faturamento.',
        href: '/dashboard/agente-financeiro',
        icon: ChatBubbleLeftRightIcon,
        color: 'from-violet-600 to-violet-800',
        border: 'border-violet-500/30',
        ring: 'hover:ring-violet-500',
    },
    {
        name: 'Configurações',
        description: 'Gerencie integrações e dados da empresa.',
        href: '/dashboard/configuracoes',
        icon: Cog6ToothIcon,
        color: 'from-slate-600 to-slate-800',
        border: 'border-slate-500/30',
        ring: 'hover:ring-slate-500',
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
                            <mod.icon className="size-6 text-white" />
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
