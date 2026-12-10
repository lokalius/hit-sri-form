import {render} from 'preact';
import {LocationProvider, ErrorBoundary, Router, Route} from 'preact-iso';
import {Enterprise} from './enterprise';
import {LoginPage, RegisterPage} from './user';

export function App() {
  return (
    <div style={{"padding": 24}}>
      <LocationProvider>
        <ErrorBoundary>
          <Router>
            <Route path="/register" component={RegisterPage}></Route>
            <Route path="/login" component={LoginPage}></Route>
            <Route path="/" component={Enterprise}></Route>
          </Router>
        </ErrorBoundary>
      </LocationProvider>
    </div>
  );
}

render(<App />, document.getElementById('app'));
