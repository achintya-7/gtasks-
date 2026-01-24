import React from 'react';
import { useRouter } from '../router/Router';
import Welcome from '../views/Welcome';
import Settings from '../views/Settings';

export default function RouterView(): React.JSX.Element {
    const { currentRoute } = useRouter();

    switch (currentRoute) {
        case 'welcome':
            return <Welcome />;
        case 'settings':
            return <Settings />;
        case 'menu':
            // TODO: Add Menu view
            return <Welcome />;
        case 'tasklists':
            // TODO: Add TaskLists view
            return <Welcome />;
        default:
            return <Welcome />;
    }
}

