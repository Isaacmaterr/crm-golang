// src/components/ProtectedRoute.js
import { Navigate } from 'react-router-dom';

const ProtectedRoute = ({ children }) => {
  const token = localStorage.getItem('token');
  console.log("ProtectedRoute token:", token);

  // Se não tem token, redirect para login
  if (!token || token === 'false'|| token === false || token === undefined || token === '') {
    return <Navigate to="/" replace />;
  }

  return children;
};

export default ProtectedRoute;