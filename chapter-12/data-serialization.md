services must communicate by exchanging bytes od ddata in a way that is meaningful to both the sender and receiver, despite the different programming languagae they are using.
process ob transforming structured data into successive btyes is known as data serialization, and the reverse process of transforming bytes back into structured data is known as deserialization.

### serializing objects:
You cannot pass in an object to net.Conn's Write method, since ift only accepts only a byte slice. go has a popular data serialization format in its encoding package.
we have encoding/binary to serialize number into byte sequence, encoding/json to serialize data into JSON format object, encoding/pem to serialize TLS certificate and private keys to files 

Gob is a biinary searilziation format native to Go, this combines the efficient of protocol buffers wiht the JSON ease of use.
Gob enocindg is also more succint in taht Glob uses less data to represnt obejcts than JSON does. 

protocol buffers use binary encoding to store or exchange information across variious platforms, faster than Go's JSON encoding. language neutral, we are using proto3 version of the format

```
message Chore {
    bool complete = 1;
    string description = 2;
}
```
we compile the .proto file to generate Go code from it.  third parties can use the same .proto file to generate code in their own language, and then they can exchange data with us using the same protocol buffers format.

### connective services with gRPC
collection of libraries that abstract many of the RPC implementation details, 
$ go get -u google.golang.org/grpc

--
we can also serialize data for long-term storage, retireve and deserialize the data and pick up where we left off.
