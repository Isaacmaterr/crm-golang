import { BrowserRouter as Router, Routes, Route } from 'react-router-dom';
import Login from "./Pages/Login";
import Dashboard from './Pages/Dashboard';
import ProtectedRoute from './Component/ProtectedRoute';

import Home from './Pages/Home';

import UserForm from './Pages/User/Form';
import UserList from './Pages/User/List';
import UserFormEdit from './Pages/User/FormEdit';

import ClientList from './Pages/Client/List';
import ClientForm from './Pages/Client/Form';
import ClientFormEdit from './Pages/Client/FormEdit';

import ProductList from './Pages/Product/List';
import ProductForm from './Pages/Product/Form';
import ProductFormEdit from './Pages/Product/FormEdit';

import ServiceList from './Pages/Service/List';
import ServiceForm from './Pages/Service/Form';
import ServiceFormEdit from './Pages/Service/FormEdit';

import SaleList from './Pages/Sale/List';
import SaleForm from './Pages/Sale/Form';
import SaleFormEdit from './Pages/Sale/FormEdit';

import CostList from './Pages/Cost/List';
import CostForm from './Pages/Cost/Form';
import CostFormEdit from './Pages/Cost/FormEdit';

import FinancialChat from './Pages/FinancialChat/Chat';
import CompanySettings from './Pages/Settings/Company';

function App() {
  return (
    <Router>
      <Routes>
        <Route path="/" element={<Login />} />
        <Route
          path="/dashboard"
          element={
            <ProtectedRoute>
              <Dashboard />
            </ProtectedRoute>
          }
        >
          <Route index element={<Home />} />

          <Route path="usuarios" element={<UserList />} />
          <Route path="cadastro" element={<UserForm />} />
          <Route path="updated/:id" element={<UserFormEdit />} />

          <Route path="clientes" element={<ClientList />} />
          <Route path="clientes/cadastro" element={<ClientForm />} />
          <Route path="clientes/editar/:id" element={<ClientFormEdit />} />

          <Route path="produtos" element={<ProductList />} />
          <Route path="produtos/cadastro" element={<ProductForm />} />
          <Route path="produtos/editar/:id" element={<ProductFormEdit />} />

          <Route path="servicos" element={<ServiceList />} />
          <Route path="servicos/cadastro" element={<ServiceForm />} />
          <Route path="servicos/editar/:id" element={<ServiceFormEdit />} />

          <Route path="vendas" element={<SaleList />} />
          <Route path="vendas/cadastro" element={<SaleForm />} />
          <Route path="vendas/editar/:id" element={<SaleFormEdit />} />

          <Route path="custos" element={<CostList />} />
          <Route path="custos/cadastro" element={<CostForm />} />
          <Route path="custos/editar/:id" element={<CostFormEdit />} />

          <Route path="agente-financeiro" element={<FinancialChat />} />

          <Route path="configuracoes" element={<CompanySettings />} />
        </Route>
      </Routes>
    </Router>
  );
}

export default App;
