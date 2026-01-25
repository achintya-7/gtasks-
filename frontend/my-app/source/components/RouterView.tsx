import React from 'react';
import { Routes, useRouter } from '../router/Router';
import Welcome from '../views/Welcome';
import Settings from '../views/Settings';
import TaskGroups from '../views/TaskGroups';

export default function RouterView(): React.JSX.Element {
    const { currentRoute } = useRouter();

    switch (currentRoute) {
        case Routes.WELCOME:
            return <Welcome />;
        case Routes.SETTINGS:
            return <Settings />;
        case Routes.TASK_GROUPS:
            return <TaskGroups />;
        case Routes.TASK_LISTS:
            // TODO: Add TaskLists view
            return <Welcome />;
        default:
            return <Welcome />;
    }
}

