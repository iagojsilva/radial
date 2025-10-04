

build: 
	go build .
add: build
	./task-cli add "Buy Groceries" 
	./task-cli add "Do Homework" 
	./task-cli add "Clean the house" 
	./task-cli add "Workout" 
	cat tasks.json

