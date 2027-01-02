# Profiles

## Capabilities

The capabilities describe what media can be encoded and decoded by the server.

### GET /pixelformat

List the pixel formats of video, a page at a time. A page has at most `limit` formats, starting at `offset`, and `count` is the number which match. Filter by `name` and `num_planes`. Returns 400 if the query is invalid.

### GET /pixelformat/{name}

Get a pixel format by its name, such as `yuv420p`. Returns 404 if there's no format with the name.
