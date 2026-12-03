import React, { useState, useRef, useEffect } from 'react';
import { Link } from 'react-router-dom';
import api from '../../Service/api';
import { TagIcon, ChartBarIcon, ListBulletIcon } from '@heroicons/react/24/outline';

const TOOL_LABELS = {
    list_services: 'Listou serviços',
    get_service_pricing: 'Calculou precificação',
    analyze_sales: 'Analisou vendas',
};

const CAPABILITIES = [
    {
        icon: TagIcon,
        title: 'Precificação de serviços',
        description: 'Avalia se o preço de um serviço está BOM, ADEQUADO ou BAIXO, considerando o custo dos produtos usados, a margem bruta e, se você informar overhead mensal e horas trabalhadas, o lucro líquido rateado.',
        example: 'O preço da escova progressiva está bom? Meu overhead é R$ 3000 em 160h/mês.',
    },
    {
        icon: ChartBarIcon,
        title: 'Faturamento e vendas',
        description: 'Analisa as vendas registradas: total de vendas, receita total, ticket médio, receita paga vs. pendente, inadimplência e quebra por status — podendo filtrar por período.',
        example: 'Como foi o faturamento do último mês? Tem muita venda pendente de pagamento?',
    },
    {
        icon: ListBulletIcon,
        title: 'Consulta de serviços cadastrados',
        description: 'Busca os serviços do salão (nome, categoria, duração e preço base) para identificar de qual serviço você está falando.',
        example: 'Quais serviços de cabelo eu tenho cadastrados?',
    },
];

function WelcomeMessage({ onPickExample }) {
    return (
        <div className="flex justify-start">
            <div className="max-w-[90%] rounded-lg px-4 py-3 text-sm bg-gray-800 text-gray-100">
                <p className="font-medium mb-2">
                    Olá! Eu sou o seu agente financeiro. Posso te ajudar com:
                </p>
                <div className="space-y-3">
                    {CAPABILITIES.map((cap) => (
                        <div key={cap.title} className="flex items-start gap-3">
                            <div className="w-8 h-8 rounded-full bg-purple-900/40 flex items-center justify-center text-purple-300 shrink-0">
                                <cap.icon className="size-4" />
                            </div>
                            <div className="flex-1">
                                <p className="text-sm font-medium text-white">{cap.title}</p>
                                <p className="text-xs text-gray-400">{cap.description}</p>
                                <button
                                    type="button"
                                    onClick={() => onPickExample(cap.example)}
                                    className="mt-1 text-xs text-indigo-400 hover:underline text-left"
                                >
                                    Exemplo: "{cap.example}"
                                </button>
                            </div>
                        </div>
                    ))}
                </div>
            </div>
        </div>
    );
}

function ToolCalls({ calls }) {
    if (!calls || calls.length === 0) return null;
    return (
        <div className="mb-2 space-y-1">
            {calls.map((c, i) => (
                <details
                    key={i}
                    className="text-xs rounded border border-gray-700 bg-gray-800 px-2 py-1"
                >
                    <summary className="cursor-pointer text-gray-300">
                        🔧 {TOOL_LABELS[c.name] || c.name}
                        {c.error ? ' (erro)' : ''}
                    </summary>
                    <pre className="mt-1 whitespace-pre-wrap break-all text-gray-400">
                        {'Parâmetros: ' + JSON.stringify(c.input) + '\n'}
                        {c.error ? 'Erro: ' + c.error : 'Resultado: ' + JSON.stringify(c.result, null, 2)}
                    </pre>
                </details>
            ))}
        </div>
    );
}

function FinancialChat() {
    const [messages, setMessages] = useState([]); // { role, content, toolCalls? }
    const [input, setInput] = useState('');
    const [sending, setSending] = useState(false);
    const [chatError, setChatError] = useState('');
    const [needsApiKey, setNeedsApiKey] = useState(false);
    const bottomRef = useRef(null);

    useEffect(() => {
        bottomRef.current?.scrollIntoView({ behavior: 'smooth' });
    }, [messages, sending]);

    const handleSend = async (e) => {
        e.preventDefault();
        const text = input.trim();
        if (!text || sending) return;

        const next = [...messages, { role: 'user', content: text }];
        setMessages(next);
        setInput('');
        setChatError('');
        setNeedsApiKey(false);
        setSending(true);
        try {
            const res = await api.post('/logado/financial-chat/chat', {
                messages: next.map(({ role, content }) => ({ role, content })),
            });
            setMessages([
                ...next,
                { role: 'assistant', content: res.data.reply, toolCalls: res.data.tool_calls },
            ]);
        } catch (err) {
            if (err.response?.status === 422) {
                setNeedsApiKey(true);
            }
            setChatError(err.response?.data?.error || 'Erro ao processar mensagem.');
        } finally {
            setSending(false);
        }
    };

    return (
        <div className="max-w-4xl mx-auto space-y-6">
            <div className="bg-gray-800/40 border border-gray-700 rounded-lg shadow p-5 flex flex-col">
                <div className="flex items-center gap-3 mb-4">
                    <div className="w-10 h-10 rounded-full bg-purple-600 flex items-center justify-center text-white font-bold text-sm shrink-0">
                        AI
                    </div>
                    <div>
                        <h2 className="text-lg font-semibold text-white">Agente Financeiro</h2>
                    </div>
                </div>
                <div className="space-y-3 overflow-y-auto max-h-[42rem] min-h-[24rem] pr-1">
                    {messages.length === 0 && <WelcomeMessage onPickExample={setInput} />}
                    {messages.map((m, i) => (
                        <div key={i} className={m.role === 'user' ? 'flex justify-end' : 'flex justify-start'}>
                            <div
                                className={`max-w-[85%] rounded-lg px-3 py-2 text-sm ${
                                    m.role === 'user'
                                        ? 'bg-indigo-600 text-white'
                                        : 'bg-gray-800 text-gray-100'
                                }`}
                            >
                                {m.role === 'assistant' && <ToolCalls calls={m.toolCalls} />}
                                <div className="whitespace-pre-wrap leading-relaxed">{m.content}</div>
                            </div>
                        </div>
                    ))}
                    {sending && <p className="text-xs text-gray-400">Pensando...</p>}
                    <div ref={bottomRef} />
                </div>

                {chatError && (
                    <div className="mt-3 rounded bg-red-900/30 border border-red-500 text-red-400 px-4 py-2 text-sm">
                        {chatError}
                        {needsApiKey && (
                            <>
                                {' '}
                                <Link to="/dashboard/configuracoes" className="underline font-medium">
                                    Configurar chave da API
                                </Link>
                            </>
                        )}
                    </div>
                )}

                <form onSubmit={handleSend} className="mt-4 flex gap-2">
                    <input
                        type="text"
                        value={input}
                        onChange={(e) => setInput(e.target.value)}
                        placeholder="Digite sua mensagem..."
                        className="flex-1 rounded border border-gray-600 bg-gray-800 px-3 py-2 text-sm text-white focus:outline-none focus:ring-2 focus:ring-indigo-500"
                    />
                    <button
                        type="submit"
                        disabled={sending || !input.trim()}
                        className="bg-indigo-500 hover:bg-indigo-400 disabled:bg-indigo-800 disabled:text-gray-400 text-white px-4 py-2 rounded text-sm font-medium transition-colors"
                    >
                        Enviar
                    </button>
                </form>
            </div>
        </div>
    );
}

export default FinancialChat;
