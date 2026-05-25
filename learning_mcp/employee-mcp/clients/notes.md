In reality, a gRPC call would be more structured
.proto file defines the service 
protoc generates Go client/server code 
app calls the client methods
MCP tool wraps those client calls

we have a similar shape, we defined the methods, but we are skipping
protobuf setup