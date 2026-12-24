.PHONY: native-configure native-raylib native native-run native-debug native-clean \
	web-raylib web-configure web web-serve web-clean clean

native-configure:
	cmake --preset native

native-raylib:
	./scripts/build-raylib.sh native

native: native-configure
	cmake --build build-native

native-run: native
	./build-native/sphere_native

native-debug: native
	gdb ./build-native/sphere_native

native-clean:
	rm -rf build-native

web-raylib:
	./scripts/build-raylib.sh web

web-configure:
	. /etc/profile.d/emscripten.sh && emcmake cmake --preset web

web: web-configure
	cmake --build build-web

web-serve:
	python3 -m http.server 8080 --bind 0.0.0.0 --directory build-web

web-clean:
	rm -rf build-web

clean: native-clean web-clean
	rm -rf .cache/raylib-6.2/build-* .cache/raylib-6.2/prefix-*
