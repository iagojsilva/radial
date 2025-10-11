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
	cat tasks.json

delete: build
	./task-cli delete $(ID)
	cat tasks.json

list: build
	./task-cli list
