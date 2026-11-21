<?xml version="1.0" encoding="UTF-8"?>
<!-- A marker: an invisible, walk-through spot a game mode refers to by its
     `tag` property (greyvar.marker / greyvar.area; server/dat/modes/README.md).
     Modes that don't use a marker ignore it. -->
<tileset version="1.10" tiledversion="1.12.2" name="marker" tilewidth="16" tileheight="16" tilecount="1" columns="1">
 <image source="../../../res/img/textures/entities/marker.png" width="16" height="16"/>
 <tile id="0" type="marker">
  <properties>
   <property name="collision_type" value="pressure"/>
  </properties>
 </tile>
</tileset>
