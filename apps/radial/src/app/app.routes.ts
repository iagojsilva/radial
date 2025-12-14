import { Route } from '@angular/router';

import { TasksPage } from "./pages/tasks/tasks-page";

export const appRoutes: Route[] = [
    { path: "", redirectTo: "tasks", pathMatch: "full" },
    { path: "tasks", component: TasksPage }
];
