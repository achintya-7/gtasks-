import axios from "axios";

export interface APIResponse<T> {
    Data?: T;
    Error?: APIError;
    Success: boolean;
}

interface APIError {
    Message: string;
    Code: string;
    Error: string;
}

export function getErrorMsg<T>(error: any): string {
    if (error instanceof Error) {
        return error.message;
    }
    
    if (axios.isAxiosError(error)) {
        return error.response?.data?.Error?.Message || error.message;
    }

    return 'An unknown error occurred';
}