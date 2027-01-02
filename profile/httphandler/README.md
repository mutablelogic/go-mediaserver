# Profiles

## Capabilities

The capabilities describe what media can be encoded and decoded by the server.

### GET /pixelformat

List the pixel formats of video by name, a page at a time. A page has at most `limit` formats, starting at `offset`, and `count` is the number which match. Filter by `name` and `num_planes`. Returns 400 if the query is invalid.

### GET /pixelformat/{name}

Get a pixel format by its name, such as `yuv420p`. Returns 404 if there's no format with the name.

### GET /sampleformat

List the sample formats of audio by name, a page at a time. A page has at most `limit` formats, starting at `offset`, and `count` is the number which match. Filter by `name` and `is_planar`. Returns 400 if the query is invalid.

### GET /sampleformat/{name}

Get a sample format by its name, such as `fltp`. Returns 404 if there's no format with the name.

### GET /channellayout

List the standard channel layouts of audio by name, a page at a time. A page has at most `limit` layouts, starting at `offset`, and `count` is the number which match. Filter by `name` and `num_channels`. Returns 400 if the query is invalid.

### GET /channellayout/{name}

Get a channel layout by its name, such as `5.1`. Returns 404 if there's no layout with the name.

### GET /codec

List the encoders and decoders by name, a page at a time. A page has at most `limit` codecs, starting at `offset`, and `count` is the number which match. Filter by `name`, `type`, `is_encoder`, `is_decoder`, and `hardware`, which is a type of device such as `cuda`.

With a `name`, such as `aac`, each codec has its options. The list can have both an encoder and a decoder of that name, and is empty if there's neither. Returns 400 if the query is invalid.

### GET /format

List the file formats which can be read and written by name, a page at a time. A page has at most `limit` formats, starting at `offset`, and `count` is the number which match. Filter by `name`, `ext`, which is a file extension, `is_input` and `is_output`.

With a `name`, such as `mp4`, each format has its options, and one which can be written has its codecs, with the default first. The list can have both a format which can be read and one which can be written, and is empty if there's neither. A format can have several names, such as `mov,mp4,m4a`, and any of them matches. Returns 400 if the query is invalid.

### GET /device

List the cameras, microphones, screens and other devices of the server by name, a page at a time. They're those which are attached when it's called. A page has at most `limit` devices, starting at `offset`, and `count` is the number which match. Filter by `name`, `format`, which is the driver, `type`, which is `audio` or `video`, `is_input` and `is_output`. Returns 400 if the query is invalid.

With `GET /changes?schema=profile&table=device`, a device which is plugged in is a `create` change, one which is removed is a `delete`, and one whose index, or whether it's the default, changes is an `update`. A change's `row` is the device's name, and its `data` is the device. Start the stream, and then list the devices, so that no changes are missed.
