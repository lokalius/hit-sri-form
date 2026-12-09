import {render} from 'preact';
import {LocationProvider, ErrorBoundary, Router, Route} from 'preact-iso';
import {Enterprise} from './enterprise';

export function App() {
  return (
    <div style={{ padding: 24 }}>
      <LocationProvider>
        <ErrorBoundary>
          <Route path="/" component={Enterprise}></Route>
        </ErrorBoundary>
      </LocationProvider>
    </div>
  );
}

render(<App />, document.getElementById('app'));
