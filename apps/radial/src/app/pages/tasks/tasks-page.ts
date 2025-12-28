import { Component, OnInit, Signal, inject, computed, signal, effect } from "@angular/core"
import { toSignal, toObservable } from '@angular/core/rxjs-interop';
import { FormsModule, FormControl, ReactiveFormsModule } from '@angular/forms';
import { uniq, isNil } from "ramda"
import { debounce, debounceTime, switchMap, startWith } from "rxjs/operators"

import { TasksService, Task } from "../../services/tasks.service"

type TasksFormControl = {
    descriptionControl: FormControl<string>,
    statusControl: FormControl<boolean>
}

type TasksProgress = {
    done: number,
    todo: number
}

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
    public readonly tasksProgress: Signal<TasksProgress> = computed(() => {
        return this.tasks().reduce((tasksProgress, task) => {
            switch (task.status) {
                case "done":
                    tasksProgress.done += 1
                    break
                case "todo":
                    tasksProgress.todo += 1
                    break
                default:
                    throw Error(`status not implemented ${task}`)
            }
            return tasksProgress
        }, {done: 0, todo: 0} as TasksProgress)
    })

    public readonly tasksFormControl: Signal<Map<number, TasksFormControl>> = computed(() => this.tasks().reduce((tasksFormControl, task) => {
        const descriptionControl = new FormControl(task.description, { nonNullable: true })
        const statusControl = new FormControl<boolean>(taskStatusToBoolean(task.status), { nonNullable: true })
        const formControls: TasksFormControl = {
            descriptionControl,
            statusControl
        }
        tasksFormControl.set(task.id, formControls)
        return tasksFormControl
    }, new Map<number, TasksFormControl>()))

    public readonly newTaskControl: FormControl<string> = new FormControl("", {nonNullable: true})

    constructor(){
        effect(() => this.tasksFormControl().forEach((formControls, id) => {
            formControls["descriptionControl"].valueChanges.pipe(
                debounceTime(600),
                switchMap((value) => this._tasksService.updateTask(id, value.trim(), undefined))
            ).subscribe((value) => {})

            formControls["statusControl"].valueChanges.pipe(
                switchMap((value) => this._tasksService.updateTask(id, undefined, taskStatusToString(value)))
            ).subscribe((value) => {})
        }))
    }
    public ngOnInit(): void {
    }

    public getTaskFormControl(id: number, controlName: "descriptionControl" | "statusControl"): FormControl {
        return this.tasksFormControl().get(id)?.[controlName]!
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

    public taskStatusToBoolean = taskStatusToBoolean
}


const taskStatusToBoolean = (taskStatus: string): boolean => taskStatus === "done" ? true : false
const taskStatusToString = (taskStatus: boolean): string => taskStatus === true ? "done" : "todo"
