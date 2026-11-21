<?xml version="1.0" encoding="UTF-8"?>
<!-- Hanging shop signs over house doors (art: res/sprites/shopsigns). Walk-
     through; within touch_range px the map object's msg (the shop's name)
     shows above it, like a signpost. The sign tiles are blank now: the
     house façades (res/sprites/interiors/buildings) paint the signs.
     noticeBoard (tile 5, blank too) is the plaza board's use spot; its art
     is the notice_board prop. -->
<tileset version="1.10" tiledversion="1.12.2" name="shopsigns" tilewidth="16" tileheight="16" tilecount="6" columns="6">
 <image source="../../../res/img/textures/entities/shopsigns.png" width="96" height="16"/>
 <tile id="0" type="signHair">
  <properties>
   <property name="collision_type" value="touch"/>
   <property name="touch_range" value="40"/>
  </properties>
 </tile>
 <tile id="1" type="signTailor">
  <properties>
   <property name="collision_type" value="touch"/>
   <property name="touch_range" value="40"/>
  </properties>
 </tile>
 <tile id="2" type="signScience">
  <properties>
   <property name="collision_type" value="touch"/>
   <property name="touch_range" value="40"/>
  </properties>
 </tile>
 <tile id="3" type="signFarm">
  <properties>
   <property name="collision_type" value="touch"/>
   <property name="touch_range" value="40"/>
  </properties>
 </tile>
 <tile id="4" type="signBank">
  <properties>
   <property name="collision_type" value="touch"/>
   <property name="touch_range" value="40"/>
  </properties>
 </tile>
 <tile id="5" type="noticeBoard"/>
</tileset>
