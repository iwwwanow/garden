.PHONY: configure build run debug clean raylib-wasm wasm-configure wasm wasm-serve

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

raylib-wasm:
	./scripts/build-raylib-wasm.sh

wasm-configure:
	emcmake cmake -S . -B build-wasm -G Ninja -DCMAKE_BUILD_TYPE=Release \
		-DCMAKE_PREFIX_PATH=$(CURDIR)/.cache/raylib-6.2/prefix \
		-DCMAKE_FIND_ROOT_PATH_MODE_PACKAGE=BOTH

wasm: wasm-configure
	cmake --build build-wasm

wasm-serve:
	python3 -m http.server 8080 --bind 0.0.0.0 --directory build-wasm
