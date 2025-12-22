import { Component, inject, OnInit, computed } from "@angular/core"
import { toSignal } from '@angular/core/rxjs-interop';
import { TasksService, Task } from "../../services/tasks.service"
import { uniq } from "ramda"

@Component({
    selector: "radial-tasks-page",
    styleUrl: "./tasks-page.scss",
    templateUrl: "./tasks-page.html",
    standalone: true,
})
export class TasksPage {
    private _tasksService = inject(TasksService)
    public readonly tasks = toSignal(this._tasksService.GetAll())
    public readonly statuses = computed(() => uniq(this.tasks()?.map(task => task.status) ??[]))
}

