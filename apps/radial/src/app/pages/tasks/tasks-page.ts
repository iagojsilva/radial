import { Component, OnInit, Signal, inject, computed, signal, effect } from "@angular/core"
import { toSignal, toObservable } from '@angular/core/rxjs-interop';
import { FormsModule, FormControl, ReactiveFormsModule } from '@angular/forms';
import { uniq, isNil } from "ramda"
import { debounce, debounceTime, switchMap, startWith } from "rxjs/operators"

import { TasksService, Task } from "../../services/tasks.service"

@Component({
    selector: "radial-tasks-page",
    styleUrl: "./tasks-page.scss",
    templateUrl: "./tasks-page.html",
    imports: [FormsModule, ReactiveFormsModule],
    standalone: true,
})
export class TasksPage implements OnInit {
    private readonly _tasksService = inject(TasksService)
    public readonly tasks = this._tasksService.tasks
    public readonly statuses = computed(() => uniq(this.tasks()?.map(task => task.status) ??[]))

    public readonly tasksFormControl: Signal<Map<number, FormControl<string>>> = computed(() => this.tasks().reduce((tasksFormControl, task) => {
        const formControl = new FormControl(task.description, { nonNullable: true })
        tasksFormControl.set(task.id, formControl)
        return tasksFormControl
    }, new Map<number, FormControl<string>>()))

    public readonly newTaskControl: FormControl<string> = new FormControl("", {nonNullable: true})

    constructor(){
        effect(() => this.tasksFormControl().forEach((formControl, id) => {
            formControl.valueChanges.pipe(debounceTime(600), switchMap((value) => this._tasksService.updateTask(id, value.trim(), undefined))).subscribe((value) => {
            })
        }))
    }
    public ngOnInit(): void {
    }

    public getTaskFormControl(id: number): FormControl<string> {
        return this.tasksFormControl().get(id)!
    }

    public onSubmit(): void {
        const description = this.newTaskControl.value
        if (isNil(description)) {
            console.log("cannot create task with empty description")
            return
        }
        this._tasksService.createTask(description).subscribe()
        this.newTaskControl.reset()
    }
}

