build:
	go build -o srvmonitor

run: build
	./srvmonitor

clean:
	rm -f srvmonitor