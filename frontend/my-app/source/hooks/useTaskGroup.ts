import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import { TaskGroupAPI, TaskGroupSelectionUpdateReq } from "../api/task_groups/api"
import { getErrorMsg } from "../api/util"

// Query keys for task groups
export const taskGroupKeys = {
    all: ['taskGroups'] as const,
    lists: () => [...taskGroupKeys.all, 'list'] as const,
}

// Hook to fetch task groups
export const useTaskGroups = (email: string) => {
    return useQuery({
        queryKey: taskGroupKeys.lists(),
        queryFn: () => new TaskGroupAPI(process.env.REACT_APP_API_URL!).getTaskGroups(email),
        staleTime: 1000 * 30, // 30 seconds
    })
}

// Hook to update the selection status of a task group
export const useUpdateTaskGroupSelection = (api: TaskGroupAPI) => {
    const queryClient = useQueryClient();

    return useMutation({
        mutationFn: (req: Array<TaskGroupSelectionUpdateReq>) => 
            api.updateTaskGroupSelection(req),
        onSuccess: () => {
            queryClient.invalidateQueries({ queryKey: taskGroupKeys.lists() });
        },
        onError: (error: any) => {
            console.error(`Failed to update task group selection: ${getErrorMsg(error)}`);
        },
    })
}