import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import React, { createContext, useContext, ReactNode } from 'react';

interface AppContextType {
    name?: string;
}

const AppContext = createContext<AppContextType | undefined>(undefined);

interface AppProviderProps {
    children: ReactNode;
    name?: string;
}

// Create a QueryClient instance
const queryClient = new QueryClient({
    defaultOptions: {
        queries: {
            retry: 1,
            refetchOnWindowFocus: false,
            staleTime: 30 * 1000, // 30 seconds
        },
        mutations: {
            retry: 1,
        },
    },
});

export function AppProvider({ children, name }: AppProviderProps): React.JSX.Element {
    return (
        <QueryClientProvider client={queryClient}>
            <AppContext.Provider value={{ name }}>
                {children}
            </AppContext.Provider>
        </QueryClientProvider>
    );
}

export function useAppContext(): AppContextType {
    const context = useContext(AppContext);
    if (!context) {
        return {};
    }
    return context;
}

