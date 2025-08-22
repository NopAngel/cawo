G = go
PATH_USRBIN = /usr/local/bin/
BIN = ./bin

compile:
	$(G) build -o $(BIN)/cawo main.go && sudo mv $(BIN)/cawo $(PATH_USRBIN)