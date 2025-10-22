build: 
	go build .
add: build
	./task-cli add "Buy Groceries" 
	./task-cli add "Do Homework" 
	./task-cli add "Clean the house" 
	./task-cli add "Workout" 
	./task-cli list


update: build
	./task-cli update 1 "Buy Groceries (Online)"
	./task-cli update 2 "Do Homework (Online)"
	./task-cli list

mark-in-progress: build
	./task-cli mark-in-progress 1
	./task-cli mark-in-progress 2
	./task-cli list

mark-done: build
	./task-cli mark-done 1
	./task-cli mark-done 2
	./task-cli list

delete: build
	./task-cli delete $(ID)
	./task-cli list


list: build
	./task-cli list todo
	./task-cli list done
	./task-cli list in-progress
	./task-cli list
