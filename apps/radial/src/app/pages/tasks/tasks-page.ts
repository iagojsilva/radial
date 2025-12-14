import { Component, inject, OnInit } from "@angular/core"
import { toSignal } from '@angular/core/rxjs-interop';
import { TasksService } from "../../services/tasks.service"

@Component({
    selector: "radial-tasks-page",
    styleUrl: "./tasks-page.scss",
    templateUrl: "./tasks-page.html",
    standalone: true,
})
export class TasksPage {
    private _tasksService = inject(TasksService)
    public tasks = toSignal(this._tasksService.GetAll())
}
