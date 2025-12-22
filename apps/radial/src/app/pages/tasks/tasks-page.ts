import { Component, inject, computed, signal, effect } from "@angular/core"
import { toSignal, toObservable } from '@angular/core/rxjs-interop';
import { FormsModule, FormControl, ReactiveFormsModule } from '@angular/forms';
import { uniq, isNil } from "ramda"
import { debounce, debounceTime, switchMap, startWith } from "rxjs/operators"

import { TasksService, Task } from "../../services/tasks.service"

@Component({
    selector: "radial-tasks-page",
    styleUrl: "./tasks-page.scss",
    templateUrl: "./tasks-page.html",
    imports: [ FormsModule, ReactiveFormsModule ],
    standalone: true,
})
export class TasksPage {
    private _tasksService = inject(TasksService)
    public readonly tasks = this._tasksService.tasks
    public readonly statuses = computed(() => uniq(this.tasks()?.map(task => task.status) ??[]))

    public readonly descriptionControl: FormControl<string> = new FormControl("", {nonNullable: true})

    public onSubmit(): void {
        const description = this.descriptionControl.value
        if (isNil(description)) {
            console.log("cannot create task with empty description")
            return
        }
        this._tasksService.createTask(description).subscribe()
        this.descriptionControl.reset()
    }
}

