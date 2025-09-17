## 编译 Proto buffer 文件命令

```bash
# 语法 protoc --go_out=. --go_opt=paths=source_relative --go-grpc_out=. --go-grpc_opt=paths=source_relative <proto文件相对路径>

# 例如：
protoc --go_out=. --go_opt=paths=source_relative --go-grpc_out=. --go-grpc_opt=paths=source_relative example/example.proto
```