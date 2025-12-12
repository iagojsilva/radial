build: 
	go build ./cmd/main.go

serve: build
	./main serve 6969

add: build
	./main add "Buy Groceries" 
	./main add "Do Homework" 
	./main add "Clean the house" 
	./main add "Workout" 
	./main list


update: build
	./main update 1 "Buy Groceries (Online)"
	./main update 2 "Do Homework (Online)"
	./main list

mark-in-progress: build
	./main mark-in-progress 1
	./main mark-in-progress 2
	./main list

mark-done: build
	./main mark-done 1
	./main mark-done 2
	./main list

delete: build
	./main delete $(ID)
	./main list


list: build
	./main list todo
	./main list done
	./main list in-progress
	./main list
