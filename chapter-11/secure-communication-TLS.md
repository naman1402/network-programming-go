### chapter 11: securing communication with TLS
TLS protocols upplies secure communication between a client and a server, provide authentication b/w clients and servers. client uses tls to encrypt its communication with the server, preventing third-party interception and manipulation.
uses handshake process, 
## forward secrecy: 
handshake method in our hypothetical conversation is an example of the Diffie-Hellman key exchange used in TLS v1.3, DH key exchange calls for the creation of new client and server key pairs, and a new symmetry key, all of which should exist for only the duration of the session.

do key exchange during handshake, creation of new client and server key pairs, and after the session the client and server shall discard the session keys.

use TLS over TCP, 
TLS is stateful; a client and a server negotiate session parameters during the initial handshake only, and once they've agreed, they echange encrypted TLS records for the duration of the session.

server side TLS: main difference is that the server eneds to present a certificate to the client as part of the handshake process., for prod use certificates from :et's Encrypt or another certificate authoirty
