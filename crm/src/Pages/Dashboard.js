import { Disclosure, DisclosureButton, DisclosurePanel } from '@headlessui/react';
import { Menu, MenuButton, MenuItems, MenuItem } from '@headlessui/react';
import {
    BellIcon,
    Bars3Icon,
    XMarkIcon,
    UserCircleIcon,
    ArrowRightOnRectangleIcon,
    UsersIcon,
    IdentificationIcon,
    CubeIcon,
    WrenchScrewdriverIcon,
    ShoppingCartIcon,
    BanknotesIcon,
    ChatBubbleLeftRightIcon,
    Cog6ToothIcon,
    HomeIcon,
} from '@heroicons/react/24/outline';
import { Link, Outlet, useLocation, useNavigate } from 'react-router-dom';

function classNames(...classes) {
    return classes.filter(Boolean).join(' ');
}

const navigation = [
    { name: 'Usuários', href: '/dashboard/usuarios', icon: UsersIcon },
    { name: 'Clientes', href: '/dashboard/clientes', icon: IdentificationIcon },
    { name: 'Produtos', href: '/dashboard/produtos', icon: CubeIcon },
    { name: 'Serviços', href: '/dashboard/servicos', icon: WrenchScrewdriverIcon },
    { name: 'Vendas', href: '/dashboard/vendas', icon: ShoppingCartIcon },
    { name: 'Custos', href: '/dashboard/custos', icon: BanknotesIcon },
    { name: 'Agente Financeiro', href: '/dashboard/agente-financeiro', icon: ChatBubbleLeftRightIcon },
    { name: 'Configurações', href: '/dashboard/configuracoes', icon: Cog6ToothIcon },
];

const pageTitles = {
    '/dashboard': { title: 'Início', icon: HomeIcon },
    '/dashboard/usuarios': { title: 'Usuários', icon: UsersIcon },
    '/dashboard/clientes': { title: 'Clientes', icon: IdentificationIcon },
    '/dashboard/produtos': { title: 'Produtos', icon: CubeIcon },
    '/dashboard/servicos': { title: 'Serviços', icon: WrenchScrewdriverIcon },
    '/dashboard/vendas': { title: 'Vendas', icon: ShoppingCartIcon },
    '/dashboard/custos': { title: 'Custos', icon: BanknotesIcon },
    '/dashboard/agente-financeiro': { title: 'Agente Financeiro', icon: ChatBubbleLeftRightIcon },
    '/dashboard/configuracoes': { title: 'Configurações', icon: Cog6ToothIcon },
};

function Dashboard() {
    const navigate = useNavigate();
    const location = useLocation();

    const logout = () => {
        localStorage.removeItem('token');
        navigate('/');
    };

    const current = Object.entries(pageTitles).reduce((found, [path, entry]) => {
        return location.pathname.startsWith(path) && path.length > (found?.path?.length || 0)
            ? { path, ...entry }
            : found;
    }, { path: '/dashboard', title: 'Dashboard', icon: HomeIcon });

    return (
        <>
            <div className="bg-white dark:bg-gray-950 scheme-light dark:scheme-dark">
                <div className="min-h-screen flex flex-col">
                    <div className="min-h-full">
                        <Disclosure as="nav" className="bg-gray-800/50">
                            <div className="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8">
                                <div className="flex h-16 items-center justify-between">
                                    <div className="flex items-center">
                                        <Link to="/dashboard" className="flex shrink-0 items-center gap-2">
                                            <img
                                                alt="Logo"
                                                src="https://tailwindcss.com/plus-assets/img/logos/mark.svg?color=indigo&shade=500"
                                                className="size-8"
                                            />
                                            <span className="hidden sm:block text-white font-semibold tracking-tight">CRM</span>
                                        </Link>
                                        <div className="hidden lg:block">
                                            <div className="ml-10 flex items-baseline space-x-1">
                                                {navigation.map((item) => {
                                                    const isCurrent = location.pathname === item.href ||
                                                        (item.href !== '/dashboard' && location.pathname.startsWith(item.href));
                                                    return (
                                                        <Link
                                                            key={item.name}
                                                            to={item.href}
                                                            aria-current={isCurrent ? 'page' : undefined}
                                                            className={classNames(
                                                                isCurrent
                                                                    ? 'bg-gray-950/50 text-white'
                                                                    : 'text-gray-300 hover:bg-white/5 hover:text-white',
                                                                'inline-flex items-center gap-1.5 rounded-md px-3 py-2 text-sm font-medium transition-colors',
                                                            )}
                                                        >
                                                            <item.icon className="size-4" aria-hidden="true" />
                                                            {item.name}
                                                        </Link>
                                                    );
                                                })}
                                            </div>
                                        </div>
                                    </div>
                                    <div className="hidden lg:block">
                                        <div className="ml-4 flex items-center md:ml-6">
                                            <button
                                                type="button"
                                                className="relative rounded-full p-1 text-gray-400 hover:text-white focus:outline-2 focus:outline-offset-2 focus:outline-indigo-500"
                                            >
                                                <span className="absolute -inset-1.5" />
                                                <span className="sr-only">View notifications</span>
                                                <BellIcon aria-hidden="true" className="size-6" />
                                            </button>

                                            <Menu as="div" className="relative ml-3">
                                                <MenuButton className="relative flex max-w-xs items-center rounded-full text-gray-400 hover:text-white focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-indigo-500">
                                                    <span className="absolute -inset-1.5" />
                                                    <span className="sr-only">Open user menu</span>
                                                    <UserCircleIcon className="size-8" />
                                                </MenuButton>

                                                <MenuItems
                                                    transition
                                                    className="absolute right-0 z-10 mt-2 w-44 origin-top-right rounded-md bg-gray-800 py-1 outline-1 -outline-offset-1 outline-white/10 transition data-closed:scale-95 data-closed:transform data-closed:opacity-0 data-enter:duration-100 data-enter:ease-out data-leave:duration-75 data-leave:ease-in"
                                                >
                                                    <MenuItem>
                                                        <button
                                                            type="button"
                                                            onClick={logout}
                                                            className="flex w-full items-center gap-2 px-4 py-2 text-sm text-gray-300 data-focus:bg-white/5 data-focus:outline-hidden"
                                                        >
                                                            <ArrowRightOnRectangleIcon className="size-4" />
                                                            Sair
                                                        </button>
                                                    </MenuItem>
                                                </MenuItems>
                                            </Menu>
                                        </div>
                                    </div>
                                    <div className="-mr-2 flex lg:hidden">
                                        <DisclosureButton className="group relative inline-flex items-center justify-center rounded-md p-2 text-gray-400 hover:bg-white/5 hover:text-white focus:outline-2 focus:outline-offset-2 focus:outline-indigo-500">
                                            <span className="absolute -inset-0.5" />
                                            <span className="sr-only">Open main menu</span>
                                            <Bars3Icon aria-hidden="true" className="block size-6 group-data-open:hidden" />
                                            <XMarkIcon aria-hidden="true" className="hidden size-6 group-data-open:block" />
                                        </DisclosureButton>
                                    </div>
                                </div>
                            </div>

                            <DisclosurePanel className="lg:hidden">
                                <div className="space-y-1 px-2 pt-2 pb-3 sm:px-3">
                                    {navigation.map((item) => {
                                        const isCurrent = location.pathname === item.href ||
                                            (item.href !== '/dashboard' && location.pathname.startsWith(item.href));
                                        return (
                                            <DisclosureButton
                                                key={item.name}
                                                as={Link}
                                                to={item.href}
                                                aria-current={isCurrent ? 'page' : undefined}
                                                className={classNames(
                                                    isCurrent ? 'bg-gray-950/50 text-white' : 'text-gray-300 hover:bg-white/5 hover:text-white',
                                                    'flex items-center gap-2 rounded-md px-3 py-2 text-base font-medium',
                                                )}
                                            >
                                                <item.icon className="size-5" aria-hidden="true" />
                                                {item.name}
                                            </DisclosureButton>
                                        );
                                    })}
                                </div>
                                <div className="border-t border-white/10 pt-4 pb-3">
                                    <div className="flex items-center px-5">
                                        <UserCircleIcon className="size-10 text-gray-400" />
                                        <div className="ml-3">
                                            <div className="text-base/5 font-medium text-white">Minha conta</div>
                                        </div>
                                        <button
                                            type="button"
                                            className="relative ml-auto shrink-0 rounded-full p-1 text-gray-400 hover:text-white focus:outline-2 focus:outline-offset-2 focus:outline-indigo-500"
                                        >
                                            <span className="absolute -inset-1.5" />
                                            <span className="sr-only">View notifications</span>
                                            <BellIcon aria-hidden="true" className="size-6" />
                                        </button>
                                    </div>
                                    <div className="mt-3 space-y-1 px-2">
                                        <DisclosureButton
                                            as="button"
                                            onClick={logout}
                                            className="flex w-full items-center gap-2 rounded-md px-3 py-2 text-base font-medium text-gray-400 hover:bg-white/5 hover:text-white"
                                        >
                                            <ArrowRightOnRectangleIcon className="size-5" />
                                            Sair
                                        </DisclosureButton>
                                    </div>
                                </div>
                            </DisclosurePanel>
                        </Disclosure>

                        <header className="relative bg-gray-800 after:pointer-events-none after:absolute after:inset-x-0 after:inset-y-0 after:border-y after:border-white/10">
                            <div className="mx-auto max-w-7xl px-4 py-6 sm:px-6 lg:px-8">
                                <div className="flex items-center gap-3">
                                    <current.icon className="size-7 text-indigo-400" aria-hidden="true" />
                                    <h1 className="text-3xl font-bold tracking-tight text-white">{current.title}</h1>
                                </div>
                            </div>
                        </header>
                        <main>
                            <div className="mx-auto max-w-7xl px-4 py-6 sm:px-6 lg:px-8"><Outlet /></div>
                        </main>
                    </div>
                </div>
            </div>
        </>
    );
}

export default Dashboard;
