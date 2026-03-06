# imload
imload (**Im**age Up**load**ing) is a simple image uploading server

## Usage
```sh
./imload
# Port is 3469
# Custom path not supported yet
```

each uploaded images will go into `public/`

> [!NOTE]
> Only `png`, `jpg` and `gif` are supported.

| Route                       | Infos                                                                 |
|-----------------------------|-----------------------------------------------------------------------|
|`localhost:3469/upload?name` | POST with optional name, PNG/JPEG/GIF Data, returns created image name|
|`localhost:3469/image/:image`| GET, PNG/JPEG/GIF Data, returns image data                            |

## Building
imload has no dependencies, except for [Go](https://go.dev)

```sh
go build .
```
