# Profiles

## Profile

A saved profile is how a file is made, by name: its format, and how its video, audio and subtitles are encoded. A file has no stream of a type which the profile doesn't have.

With `GET /changes?schema=profile&table=profile`, there's a change when a profile is created, updated or deleted. It doesn't say which, so list the profiles again.

### GET /profile

List the saved profiles by name, a page at a time. A page has at most `limit` profiles, and never more than 100, starting at `offset`, and `count` is the number of them all. Returns 400 if the query is invalid.

### POST /profile

Save a new profile. The name starts with a letter, and has up to 64 letters, digits, hyphens and underscores. Returns 400 if the name isn't valid, or if the server can't use the settings, such as when it doesn't have the encoder, or the format can't have the codec, and 409 if there's a profile with the name.

### GET /profile/{name}

Get a saved profile by its name. Returns 404 if there's no profile with the name.

### PUT /profile/{name}

Replace the description and all the settings of a saved profile. The `serial` is that of the profile when it was read. Returns 400 if there's no serial, or if the server can't use the settings, 404 if there's no profile with the name, and 409 if it was updated since it was read.

### DELETE /profile/{name}

Delete a saved profile, and return it as it was. The `serial` is that of the profile when it was read. Returns 400 if there's no serial, 404 if there's no profile with the name, and 409 if it was updated since it was read.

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

### GET /hardware

List the GPUs and other hardware of the server which can decode, filter or encode video, by type, a page at a time. A GPU is listed once for each type it has, such as `cuda` and `vulkan`. A page has at most `limit`, starting at `offset`, and `count` is the number which match. Filter by `type` and `is_default`. Returns 400 if the query is invalid.

The default is the one which is used first when a profile's hardware is `auto` or `required`, rather than a type, unless it can't encode the video. There's none when the server only has drivers which use the CPU. The hardware is detected the first time it's listed, which can take a few seconds, and isn't detected again until the server restarts.
