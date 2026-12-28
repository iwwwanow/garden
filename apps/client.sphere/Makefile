.PHONY: native-configure native-raylib native-rmlui native-libwebsockets fetch-json native native-test native-run native-debug native-clean \
	web-raylib web-rmlui web-configure web web-serve web-clean clean

native-configure:
	cmake --preset native

native-raylib:
	./scripts/build-raylib.sh native

native-rmlui:
	./scripts/build-rmlui.sh native

native-libwebsockets:
	./scripts/build-libwebsockets.sh native

fetch-json:
	./scripts/fetch-json.sh

native: native-configure
	cmake --build build-native

native-test: native-configure
	cmake --build build-native --target sphere_tests world_protocol_tests world_url_tests
	ctest --test-dir build-native --output-on-failure

native-run: native
	./build-native/sphere_native

native-debug: native
	gdb ./build-native/sphere_native

native-clean:
	rm -rf build-native

web-raylib:
	./scripts/build-raylib.sh web

web-rmlui:
	./scripts/build-rmlui.sh web

web-configure:
	. /etc/profile.d/emscripten.sh && emcmake cmake --preset web

web: web-configure
	cmake --build build-web

web-serve:
	python3 -m http.server 8080 --bind 0.0.0.0 --directory build-web

web-clean:
	rm -rf build-web

clean: native-clean web-clean
	rm -rf .cache/raylib-6.2/build-* .cache/raylib-6.2/prefix-* \
		.cache/rmlui-6.3/build-* .cache/rmlui-6.3/prefix-* \
		.cache/nlohmann-json-3.12.0 .cache/libwebsockets-4.5.8
