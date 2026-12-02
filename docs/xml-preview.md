# Experimental XML geometry preview

Open `GeoFlip-XML-preview.html` locally in a desktop browser. XML to KML is 2D visualization only. Reverse conversion supports a single polygon without holes, using an explicitly selected XML template with zero vertex altitudes and a uniform altitude reference. Output is an unverified `.draft.xml`, not an approved boundary. No coordinate reference or altitude semantics are established; do not use output for operational decisions. Use only fictional test geometry. No user sample files are included. KMZ and ESRI SHP are not part of this preview. Native Go application unchanged.

Verification: Chromium DOM and synthetic forward/reverse download flow tested; direct file navigation was blocked by the test environment. Native Piccolo and Google Earth testing outstanding.
