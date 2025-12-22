import { Injectable, inject } from "@angular/core"
import { HttpClient } from "@angular/common/http"
import { Observable } from "rxjs"

export interface Task {
    id: number,
    description: string,
    status: string,
    createdAt: Date,
    updatedAt: Date,
}

interface CreatableTask {
    description: string,
}

// TODO: Get from environment
const API_URL = "http://localhost:6969"

@Injectable({
    providedIn: 'root'
})

export class TasksService {
    private _httpClient = inject(HttpClient)

    public GetAll(): Observable<Array<Task>> {
        const GET_ALL_PATH = "/tasks"
        const FULL_URL = API_URL + GET_ALL_PATH
        return this._httpClient.get<Array<Task>>(FULL_URL)
    }
    public CreateTask(description: string): Observable<Task> {
        const GET_ALL_PATH = "/tasks"
        const FULL_URL = API_URL + GET_ALL_PATH
        const creatableTask: CreatableTask = { description }
        return this._httpClient.post<Task>(FULL_URL, creatableTask)
    }
}
