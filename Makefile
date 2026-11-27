.PHONY: server webclient proto datlint dat-editor tidy test sprites sprites-check tilesets-export

server:
	$(MAKE) -C server

webclient:
	$(MAKE) -C webclient

proto:
	$(MAKE) -C protocol install

datlint:
	$(MAKE) -C datlint
	cd datlint && ./greyvar-datlint
	# maps draw the same in Tiled and the game (res/tools/fix_draw_order.py)
	python3 res/tools/fix_draw_order.py --check
	# map tile layers follow res/ART_RULES.md "Map layers" (res/tools/map_layers.py)
	python3 res/tools/map_layers.py --check

dat-editor:
	$(MAKE) -C dat-editor build

tidy:
	cd datlib && go mod tidy
	cd server && go mod tidy
	cd dat-editor && go mod tidy
	cd datlint && go mod tidy
	cd world-generator && go mod tidy
	cd sprite-generator && go mod tidy

# Regenerate layered sprite sheets, rig.json and entdef .tsx from res/sprites/<rig>.
sprites:
	go run ./sprite-generator build res/sprites/player
	go run ./sprite-generator build res/sprites/adult
	go run ./sprite-generator flora build res/sprites/flora
	go run ./sprite-generator flora build res/sprites/crops
	go run ./sprite-generator tiles animate res/sprites/water
	go run ./sprite-generator tiles faces res/sprites/faces

# Export hand-edited GIMP tilesets to their PNGs (needs GIMP 3) and
# regenerate the rows the sprite tools own (the water tide in grass_terrains,
# which also re-encodes the PNG the way the checks expect). The .xcf is the
# source; never paint the PNG directly.
tilesets-export:
	XCF=res/img/textures/tilesets/grass_terrains.xcf PNG=res/img/textures/tilesets/grass_terrains.png \
		gimp-console -i --quit --batch-interpreter python-fu-eval -b "exec(open('res/tools/gimp_export.py').read())"
	go run ./sprite-generator tiles animate res/sprites/water

# Fail if a rig is invalid or its generated files are stale.
sprites-check:
	go run ./sprite-generator check res/sprites/player
	go run ./sprite-generator check res/sprites/adult
	go run ./sprite-generator flora check res/sprites/flora
	go run ./sprite-generator flora check res/sprites/crops
	go run ./sprite-generator tiles animate-check res/sprites/water
	go run ./sprite-generator tiles faces-check res/sprites/faces

test: sprites-check
	python3 -m unittest discover -s res/tools -p 'test_*.py'
	cd sprite-generator && go test ./...
	cd datlib && go test ./...
	cd datlint && go test ./...
	cd server && go test ./...
