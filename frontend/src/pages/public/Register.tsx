import { useState, type FormEvent } from 'react';
import { Link, useNavigate } from 'react-router-dom';
import { api } from '../../api';

export function Register() {
  const navigate = useNavigate();
  const [name, setName] = useState('');
  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [error, setError] = useState('');
  const [loading, setLoading] = useState(false);

  const handleSubmit = async (e: FormEvent) => {
    e.preventDefault();
    setLoading(true);
    setError('');
    
    try {
      const res = await api.register({ name, email, password });
      if (res.success) {
        alert('Registration successful! Please login.');
        navigate('/login');
      } else {
        setError(res.error || 'Registration failed');
      }
    } catch (err) {
      setError('An error occurred during registration.');
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="container py-16" style={{ maxWidth: '400px' }}>
      <div className="card">
        <h2 className="text-xl mb-6 text-center">Create an account</h2>
        <form onSubmit={handleSubmit} className="flex" style={{ flexDirection: 'column', gap: '1rem' }}>
          {error && <div style={{color: 'var(--error-color)', fontSize: '0.875rem', textAlign: 'center'}}>{error}</div>}
          <div>
            <label className="text-sm font-bold mb-2 block">Name</label>
            <input 
              type="text" 
              placeholder="Your Name" 
              value={name}
              onChange={e => setName(e.target.value)}
              required
            />
          </div>
          <div>
            <label className="text-sm font-bold mb-2 block">Email</label>
            <input 
              type="email" 
              placeholder="you@example.com" 
              value={email}
              onChange={e => setEmail(e.target.value)}
              required
            />
          </div>
          <div>
            <label className="text-sm font-bold mb-2 block">Password</label>
            <input 
              type="password" 
              placeholder="••••••••" 
              value={password}
              onChange={e => setPassword(e.target.value)}
              required
            />
          </div>
          <button type="submit" className="btn btn-primary mt-4" disabled={loading}>
            {loading ? 'Creating...' : 'Register'}
          </button>
        </form>
        <p className="text-center mt-4 text-sm text-secondary">
          Already have an account? <Link to="/login" className="hover:text-primary" style={{textDecoration: 'underline'}}>Login</Link>
        </p>
      </div>
    </div>
  );
}
