build: 
	go build .
add: build
	./task-cli add "Buy Groceries" 
	cat tasks.json
	./task-cli add "Do Homework" 
	cat tasks.json
	./task-cli add "Clean the house" 
	cat tasks.json
	./task-cli add "Workout" 
	cat tasks.json

delete: build
	./task-cli delete $(ID)
	cat tasks.json

list: build
	./task-cli list
