## tool

```
npm install -g @bufbuild/protoc-gen-es
```

```
go install github.com/bufbuild/buf/cmd/buf@latest
go install github.com/fullstorydev/grpcurl/cmd/grpcurl@latest
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install connectrpc.com/connect/cmd/protoc-gen-connect-go@latest
```

## 生成方法

proto フォルダで以下を実行

```
buf lint
buf generate
```
