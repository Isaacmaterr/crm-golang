import { BrowserRouter as Router, Routes, Route } from 'react-router-dom';
import Login from "./Pages/Login";
import Dashboard from './Pages/Dashboard';
import Form from './Pages/Products/Form';
import List from './Pages/Products/List';
import ProtectedRoute from './Component/ProtectedRoute';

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
          <Route index element={<List />} />
          <Route path="cadastro" element={<Form />} />
        </Route>
      </Routes>
    </Router>
  );
}

export default App;