import React, { createContext, useContext, useState, ReactNode } from 'react';

export type Route = 'welcome' | 'settings' | 'menu' | 'tasklists';

interface RouterContextType {
    currentRoute: Route;
    navigate: (route: Route) => void;
    goBack: () => void;
    history: Route[];
}

const RouterContext = createContext<RouterContextType | undefined>(undefined);

interface RouterProps {
    children: ReactNode;
    initialRoute?: Route;
}

export function Router({ children, initialRoute = 'welcome' }: RouterProps): React.JSX.Element {
    const [history, setHistory] = useState<Route[]>([initialRoute]);
    const currentRoute = history[history.length - 1] || initialRoute;

    const navigate = (route: Route) => {
        setHistory((prev) => [...prev, route]);
    };

    const goBack = () => {
        setHistory((prev) => {
            if (prev.length > 1) {
                return prev.slice(0, -1);
            }
            return prev;
        });
    };

    return (
        <RouterContext.Provider value={{ currentRoute, navigate, goBack, history }}>
            {children}
        </RouterContext.Provider>
    );
}

export function useRouter(): RouterContextType {
    const context = useContext(RouterContext);
    if (!context) {
        throw new Error('useRouter must be used within Router');
    }
    return context;
}

