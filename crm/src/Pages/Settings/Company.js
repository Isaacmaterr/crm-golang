import React, { useState } from 'react';
import api from '../../Service/api';

function CompanySettings() {
    const [apiKey, setApiKey] = useState('');
    const [savingKey, setSavingKey] = useState(false);
    const [keyError, setKeyError] = useState('');
    const [keySuccess, setKeySuccess] = useState('');

    const handleSaveKey = async (e) => {
        e.preventDefault();
        setKeyError('');
        setKeySuccess('');
        setSavingKey(true);
        try {
            await api.post('/logado/financial-chat/api-key', { api_key: apiKey });
            setKeySuccess('Chave salva com sucesso!');
            setApiKey('');
        } catch (err) {
            setKeyError(err.response?.data?.error || 'Erro ao salvar chave.');
        } finally {
            setSavingKey(false);
        }
    };

    return (
        <div className="max-w-2xl mx-auto space-y-6">
            <div className="bg-gray-800/40 border border-gray-700 rounded-lg shadow p-5">
                <div className="flex items-center gap-3 mb-4">
                    <div className="w-10 h-10 rounded-full bg-purple-600 flex items-center justify-center text-white font-bold text-sm shrink-0">
                        AI
                    </div>
                    <div>
                        <h2 className="text-lg font-semibold text-white">
                            Integração com o Agente Financeiro
                        </h2>
                        <p className="text-xs text-gray-400">
                            Powered by Claude Haiku
                        </p>
                    </div>
                </div>

                <div className="rounded bg-gray-900/40 border border-gray-700 p-3 text-sm text-gray-300 mb-4">
                    Esta chave é usada pelo Agente Financeiro para consultar a IA (Claude) e analisar a
                    precificação dos seus serviços. Sem ela, o chat não funciona.
                </div>

                <form onSubmit={handleSaveKey} className="space-y-3">
                    <label className="block text-sm font-medium text-gray-300">
                        Chave da API Anthropic
                    </label>
                    <div className="flex gap-2">
                        <input
                            type="password"
                            value={apiKey}
                            onChange={(e) => setApiKey(e.target.value)}
                            placeholder="sk-ant-..."
                            minLength={10}
                            className="flex-1 rounded border border-gray-600 bg-gray-800 px-3 py-2 text-sm text-white focus:outline-none focus:ring-2 focus:ring-purple-500"
                        />
                        <button
                            type="submit"
                            disabled={savingKey || !apiKey}
                            className="bg-purple-600 hover:bg-purple-700 disabled:bg-purple-900 disabled:text-gray-400 text-white px-4 py-2 rounded text-sm font-medium transition-colors"
                        >
                            {savingKey ? 'Salvando...' : 'Salvar'}
                        </button>
                    </div>
                    {keyError && <p className="text-xs text-red-400">{keyError}</p>}
                    {keySuccess && <p className="text-xs text-green-400">{keySuccess}</p>}
                    <p className="text-xs text-gray-500">
                        A chave é criptografada antes de ser armazenada. Você pode atualizá-la a qualquer momento.
                    </p>
                </form>
            </div>
        </div>
    );
}

export default CompanySettings;
