# Identixia FaceSDK for Go

Go bindings for the Identixia Face SDK for server and desktop face recognition and liveness detection.

<!-- identixia-sample-links -->
See the [Identixia Face SDK sample apps](https://github.com/identixia-IDV/identixia-face-samples) for platform examples and [release downloads](https://github.com/identixia-IDV/identixia-face-samples/releases).

```bash
go get github.com/identixia-IDV/facesdk-go/v2@v2.0.4
```

Point cgo at the SDK library folder, for example:

```bash
export CGO_LDFLAGS="-L/path/to/identixia-facesdk/lib/linux-x86_64"
```

## Models, license, and grant

This package does not contain models. Download the edition you licensed:

```
https://downloads.identixia.com/facesdk/2.0.4/models/
```

Ship `catalog.ixm`, the model files, `license.txt`, and `grant.json` with the app or server.
A license key is required to open the models.
