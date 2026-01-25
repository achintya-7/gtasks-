import React from 'react';
import { useInput } from 'ink';
import { Routes, useRouter } from '../router/Router';

interface NavigationHandlerProps {
    children: React.ReactNode;
}

export default function NavigationHandler({ children }: NavigationHandlerProps): React.JSX.Element {
    const { currentRoute, navigate } = useRouter();

    useInput((input, key) => {
        // Global navigation shortcuts
        if ((input === 's' || input === 'S') && currentRoute === Routes.WELCOME) {
            navigate(Routes.SETTINGS);
        }
        if ((input === 'g' || input === 'G') && currentRoute === Routes.WELCOME) {
            navigate(Routes.TASK_GROUPS);
        }

        // ESC key goes back
        if (key.escape) {
            // Navigation handled by individual views
        }

        // Quit with Ctrl+C or Q
        if (key.ctrl && input === 'c') {
            process.exit(0);
        }

        if (input === 'q' || input === 'Q') {
            process.exit(0);
        }
    });

    return <>{children}</>;
}

