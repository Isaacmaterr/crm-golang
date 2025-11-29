import axios from 'axios';

// Configuração base do axios
const api = axios.create({
    baseURL: 'http://localhost:8080',
    timeout: 10000,
    headers: {
        'Content-Type': 'application/json',
    },
});
api.defaults.headers.common['Referrer-Policy'] = 'no-referrer-when-downgrade';
// Interceptor para requests
api.interceptors.request.use(

    (config) => {
        
        if (config.url !== '/login') {
            // Você pode adicionar tokens de autenticação aqui
            const token = localStorage.getItem('token');

            if (token) {

                config.headers.Authorization = `Bearer ${token}`;
            }
        }
        console.log(config);
        return config;
    },
    (error) => {
        return Promise.reject(error);
    }
);

// Interceptor para responses
api.interceptors.response.use(
    (response) => {
        return response;
    },
    (error) => {
        // Tratamento global de erros
        if (error.response?.status === 401) {
            // Redirecionar para login se não autorizado
            localStorage.removeItem('token');
            window.location.href = '/';
        }
        return Promise.reject(error);
    }
);

export default api;