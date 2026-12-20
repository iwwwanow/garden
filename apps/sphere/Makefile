.PHONY: configure build run debug clean

configure:
	cmake -S . -B build -G Ninja -DCMAKE_CXX_COMPILER=g++

build: configure
	cmake --build build

run: build
	./build/sphere_game

debug: build
	gdb ./build/sphere_game

clean:
	rm -rf build
