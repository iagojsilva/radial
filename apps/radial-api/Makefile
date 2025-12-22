build: 
	go build ./cmd/main.go

serve: build
	./main serve 6969

add: build
	./main add "Buy groceries"
#   ./main add "Do homework"
#   ./main add "Clean the house"
#   ./main add "Workout"
#   ./main add "Wash the dishes"
#   ./main add "Take out the trash"
#   ./main add "Pay electricity bill"
#   ./main add "Pay internet bill"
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
