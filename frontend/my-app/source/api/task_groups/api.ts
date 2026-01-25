import axios from "axios";
import { APIResponse, getErrorMsg } from "../util";

export interface TaskGroup {
    task_group_name: string;
    task_group_id: string;
    is_selected: boolean;
}

export interface TaskGroupSelectionUpdateReq {
    task_group_id: string;
    is_selected: boolean;
}

export class TaskGroupAPI {
    private readonly apiUrl: string;

    constructor(apiUrl: string) {
        this.apiUrl = apiUrl;
    }
    
    // Fetch all task groups with their selection status
    async getTaskGroups(email: string): Promise<TaskGroup[]> {
        try {
            const resp = await axios.get<APIResponse<TaskGroup[]>>(`${this.apiUrl}/task-groups?email=${email}`);
            return resp.data.Data ?? [];
        } catch (error: any) {
            const errorMsg = getErrorMsg(error);
            throw new Error(`Failed to fetch task groups: ${errorMsg}`);
        }
    }
    
    // Update the selection status of a task group
    async updateTaskGroupSelection(req: Array<TaskGroupSelectionUpdateReq>): Promise<string> {
    try {
      const resp = await axios.put<APIResponse<string>>(`${this.apiUrl}/task-groups`, req);
      return resp.data.Data ?? "";
    } catch (error: any) {
      const errorMsg = getErrorMsg(error);
      throw new Error(`Failed to update task group selections: ${errorMsg}`);
    }
  }
}