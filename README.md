# imload
imload (**Im**age Up**load**ing) is a simple image uploading server

## Usage
```sh
./imload
# Custom path not supported yet
```

each uploaded images will go into `public/`

> [!NOTE]
> Only `png`, `jpg` and `gif` are supported.

## Building
imload has no dependencies, except for [Go](https://go.dev)

```sh
go build .
```
