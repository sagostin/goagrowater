# Offline Tile Setup Guide

This guide covers how to set up offline map tiles for self-hosted Agrowater deployments without internet connectivity.

## Overview

Agrowater uses Leaflet with OpenStreetMap tiles by default. For offline operation, you can:
1. Download `.mbtiles` files containing pre-rendered tiles
2. Serve them via a local tile server
3. Configure Agrowater to use your local tile source

## Tools Required

### 1. Tile Downloader

Download tiles using `brouter` or `vtiles`:

```bash
# Using brouter
brouter --download --arealimit=5000000 --overwrite \
  --segmentfile=/tmp/segment.dat \
  --profile= hiking \
  --format=mbtiles \
  /path/to/region.mbtiles
```

Or use `pg_tileserv` for PostGIS-based tile serving.

### 2. Serving Tiles

#### Option A: Simple File Server (Development)

```bash
# Serve .mbtiles with mbtileserver
docker run --rm -v /path/to/tiles:/data -p 8080:5000 \
  ghcr.io/consbio/mbtileserver:latest
```

#### Option B: tileserver-gl (Recommended for Production)

```bash
docker run --rm -v /path/to/tiles:/data -p 8080:80 \
  maptiler/tileserver-gl
```

This serves:
- TileJSON at `/styles.json`
- Individual tiles at `/styles/{id}/{z}/{x}/{y}.png`
- WMTS capabilities

### 3. Generating Custom Tiles

For orchard/farm regions, you may want custom styling:

```bash
# Using tippecanoe to generate vector tiles
tippecanoe -o region.mbtiles \
  --force \
  --zoom 0-18 \
  --include=landuse \
  --include=farm \
  --include=orchard \
  /path/to/geojson/region.geojson
```

## Configuration

### Agrowater Frontend

Set the tile URL in your environment or config:

```bash
# .env
VITE_TILE_URL=http://localhost:8080/styles/osm/{z}/{x}/{y}.png
```

Or set it at runtime in the map interface using the TileSources component.

### Docker Compose

Add a tile server to your `docker-compose.yml`:

```yaml
tileserver:
  image: maptiler/tileserver-gl
  volumes:
    - ./tiles:/data:ro
  ports:
    - "8081:80"
```

Update frontend to use `http://tileserver:80/styles/osm/{z}/{x}/{y}.png`.

## Recommended Tile Regions

### Okanagan Valley (British Columbia)

Download area bounding box:
- North: 50.0°N
- South: 49.0°N  
- East: -118.0°W
- West: -120.5°W

Zoom levels: 10-16 for regional, 17-18 for orchard detail.

### Thompson Valley

Download area bounding box:
- North: 51.5°N
- South: 50.0°N
- East: -119.5°W
- West: -122.0°W

## Storage Requirements

| Region Size | Zoom Levels | Estimated Size |
|-------------|-------------|----------------|
| 100km × 100km | 10-16 | ~500 MB |
| 100km × 100km | 10-18 | ~2 GB |
| 200km × 200km | 10-16 | ~2 GB |
| 200km × 200km | 10-18 | ~8 GB |

## Offline Weather Data

For offline water budgeting, use static mode:

1. Export climate data from a nearby weather station
2. Input as monthly rainfall/ETo values in Agrowater
3. System will use static calculations without live weather API

## Troubleshooting

### Tiles Not Loading

1. Check tile server is running: `curl http://localhost:8080/styles.json`
2. Verify CORS headers if accessing from different origin
3. Check zoom level range is supported by your tiles

### Performance Issues

- Use vector tiles (.pbf) instead of raster (.png) for faster rendering
- Enable tile caching in the browser
- Consider using mbtiles with an sqlite WAL mode for concurrent reads

## Enterprise Option

For large-scale deployments, use MapTiler Server or MapBox with offline packs.

## See Also

- [FAO Reference](../standards/fao-reference.md) — Water budgeting calculations
- [Docker Setup](../docker/docker-compose.yml) — Self-hosted deployment
