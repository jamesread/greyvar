# Run inside GIMP 3 (python-fu): export an .xcf, all visible layers
# flattened, to a PNG. Used by `make tilesets-export`:
#   XCF=... PNG=... gimp-console -i --quit --batch-interpreter python-fu-eval \
#       -b "exec(open('res/tools/gimp_export.py').read())"
import os
import gi
gi.require_version('Gimp', '3.0')
from gi.repository import Gimp, Gio

img = Gimp.file_load(Gimp.RunMode.NONINTERACTIVE, Gio.File.new_for_path(os.environ['XCF']))
flat = img.duplicate()
flat.merge_visible_layers(Gimp.MergeType.CLIP_TO_IMAGE)
Gimp.file_save(Gimp.RunMode.NONINTERACTIVE, flat, Gio.File.new_for_path(os.environ['PNG']), None)
print('exported', os.environ['XCF'], '->', os.environ['PNG'], img.get_width(), 'x', img.get_height())
