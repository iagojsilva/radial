import { Injectable, inject, signal, WritableSignal } from "@angular/core"
import { HttpClient } from "@angular/common/http"
import { Observable } from "rxjs"
import { tap } from "rxjs/operators"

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

interface UpdatableTask {
    description: string,
    status: string,
}

// TODO: Get from environment
const API_URL = "http://localhost:6969"

@Injectable({
    providedIn: 'root'
})

export class TasksService {
    private _httpClient = inject(HttpClient)
    public readonly tasks: WritableSignal<Array<Task>> = signal([])

    constructor(){
        this._load()
    }

    private async _load(): Promise<void> {
        this.getAll().subscribe(tasks => {
            this.tasks.set(tasks)
        })
    }

    public getAll(): Observable<Array<Task>> {
        const GET_ALL_PATH = "/tasks"
        const FULL_URL = API_URL + GET_ALL_PATH
        return this._httpClient.get<Array<Task>>(FULL_URL)
    }
    public createTask(description: string): Observable<Task> {
        const GET_ALL_PATH = "/tasks"
        const FULL_URL = API_URL + GET_ALL_PATH
        const creatableTask: CreatableTask = { description }
        return this._httpClient.post<Task>(FULL_URL, creatableTask).pipe(tap(() => this._load()))
    }
    public updateTask(id: number, description: string | undefined, status: string | undefined): Observable<Task> {
        const GET_ALL_PATH = "/tasks/" + id
        const FULL_URL = API_URL + GET_ALL_PATH
        const creatableTask: UpdatableTask = { description: description ?? "", status: status ?? ""}
        return this._httpClient.post<Task>(FULL_URL, creatableTask).pipe(tap(() => this._load()))
    }
}
