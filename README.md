# ghcr-visibility-test

ビルドから ghcr.io への公開までを確かめるためのサンプル。ポート 8080(`PORT` で変更)で、あいさつを返す。

```bash
docker build -t sample .
docker run --rm -p 127.0.0.1:8788:8080 sample
curl http://127.0.0.1:8788/
```
