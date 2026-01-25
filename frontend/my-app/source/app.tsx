import React from 'react';
import { Router, Routes } from './router/Router';
import { AppProvider } from './context/AppContext';
import RouterView from './components/RouterView';
import NavigationHandler from './components/NavigationHandler';

interface AppProps {
	name?: string;
}

export default function App({ name }: AppProps): React.JSX.Element {
	return (
		<AppProvider name={name}>
			<Router initialRoute={Routes.WELCOME}>
				<NavigationHandler>
					<RouterView />
				</NavigationHandler>
			</Router>
		</AppProvider>
	);
}

