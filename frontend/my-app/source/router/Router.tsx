import React, { createContext, useContext, useState, ReactNode } from 'react';

export enum Routes {
    WELCOME = 'welcome',
    SETTINGS = 'settings',
    TASK_GROUPS = 'task_groups',
    TASK_LISTS = 'task_lists',
}

interface RouterContextType {
    currentRoute: Routes;
    navigate: (route: Routes) => void;
    goBack: () => void;
    history: Routes[];
}

const RouterContext = createContext<RouterContextType | undefined>(undefined);

interface RouterProps {
    children: ReactNode;
    initialRoute?: Routes;
}

export function Router({ children, initialRoute = Routes.WELCOME }: RouterProps): React.JSX.Element {
    const [history, setHistory] = useState<Routes[]>([initialRoute]);
    const currentRoute = history[history.length - 1] || initialRoute;

    const navigate = (route: Routes) => {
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

