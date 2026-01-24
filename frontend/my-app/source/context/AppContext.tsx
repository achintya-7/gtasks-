import React, { createContext, useContext, ReactNode } from 'react';

interface AppContextType {
    name?: string;
}

const AppContext = createContext<AppContextType | undefined>(undefined);

interface AppProviderProps {
    children: ReactNode;
    name?: string;
}

export function AppProvider({ children, name }: AppProviderProps): React.JSX.Element {
    return (
        <AppContext.Provider value={{ name }}>
            {children}
        </AppContext.Provider>
    );
}

export function useAppContext(): AppContextType {
    const context = useContext(AppContext);
    if (!context) {
        return {};
    }
    return context;
}

