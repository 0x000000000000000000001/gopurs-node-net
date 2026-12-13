module Test.Main (main) where

import Prelude

import Data.Either (Either(..))
import Data.Maybe (Maybe(..))
import Effect (Effect)
import Effect.Aff (Aff, makeAff, nonCanceler, runAff_)
import Effect.Console (log)
import Effect.Exception (error, throwException)
import Effect.Ref as Ref
import Node.Buffer (toString)
import Node.Encoding (Encoding(..))
import Node.EventEmitter (on_, once_)
import Node.Net as Net
import Node.Net.Server as Server
import Node.Net.Socket as Socket
import Node.Net.SocketAddress as SocketAddress
import Node.Net.Types (IpFamily(..), SocketReadyState(..))
import Node.Stream as Stream
import Test.Assert (assertEqual, assertTrue)

main :: Effect Unit
main = do
  testIpHelpers
  testSocketAddress
  runAff_
    ( case _ of
        Left err -> throwException err
        Right _ -> log "All node-net tests passed."
    )
    testTcpRoundtrip

testIpHelpers :: Effect Unit
testIpHelpers = do
  assertEqual { expected: Just IPv4, actual: Net.isIP "127.0.0.1" }
  assertEqual { expected: Just IPv6, actual: Net.isIP "::1" }
  assertEqual { expected: Just IPv6, actual: Net.isIP "::ffff:127.0.0.1" }
  assertEqual { expected: Nothing, actual: Net.isIP "not-an-ip" }
  assertEqual { expected: Nothing, actual: Net.isIP "127.0.0.1:80" }
  assertEqual { expected: 4, actual: Net.isIP' "0.0.0.0" }
  assertEqual { expected: 6, actual: Net.isIP' "2001:db8::1" }
  assertEqual { expected: 0, actual: Net.isIP' "" }
  assertTrue (Net.isIPv4 "127.0.0.1")
  assertTrue (not (Net.isIPv4 "::1"))
  assertTrue (Net.isIPv6 "::1")
  assertTrue (not (Net.isIPv6 "127.0.0.1"))

testSocketAddress :: Effect Unit
testSocketAddress = do
  sa4 <- SocketAddress.newIpv4 { address: "127.0.0.1", port: 8080 }
  assertEqual { expected: "127.0.0.1", actual: SocketAddress.address sa4 }
  assertEqual { expected: IPv4, actual: SocketAddress.family sa4 }
  assertEqual { expected: 8080, actual: SocketAddress.port sa4 }

  sa6 <- SocketAddress.newIpv6 { address: "::1", flowLabel: 42, port: 9090 }
  assertEqual { expected: "::1", actual: SocketAddress.address sa6 }
  assertEqual { expected: IPv6, actual: SocketAddress.family sa6 }
  assertEqual { expected: 9090, actual: SocketAddress.port sa6 }
  assertEqual { expected: Just 42, actual: SocketAddress.flowLabel sa6 }

testTcpRoundtrip :: Aff Unit
testTcpRoundtrip = makeAff \done -> do
  received <- Ref.new ""
  serverSawConn <- Ref.new false
  clientConnected <- Ref.new false
  clientReady <- Ref.new false

  server <- Server.createTcpServer
  listeningBefore <- Server.listening server
  assertEqual { expected: false, actual: listeningBefore }

  server # on_ Server.errorH \err ->
    done (Left err)

  server # on_ Server.connectionH \socket -> do
    Ref.write true serverSawConn
    let sDuplex = Socket.toDuplex socket
    lAddr <- Socket.localAddress socket
    lPort <- Socket.localPort socket
    lFam <- Socket.localFamily socket
    rPort <- Socket.remotePort socket
    rFam <- Socket.remoteFamily socket
    if lAddr /= "127.0.0.1" || lPort <= 0 || lFam /= IPv4 || rPort <= 0 || rFam /= IPv4 then
      done (Left (error "Unexpected server-side socket address metadata"))
    else do
      void $ Stream.writeString sDuplex UTF8 "Hello socket\n"
      void $ Stream.writeString sDuplex UTF8 "Server is ending connection\n"
      Stream.end sDuplex

  server # once_ Server.closeH do
    listeningAfter <- Server.listening server
    gotConn <- Ref.read serverSawConn
    gotConnect <- Ref.read clientConnected
    gotReady <- Ref.read clientReady
    payload <- Ref.read received
    let expected = "Hello socket\nServer is ending connection\n"
    if listeningAfter then
      done (Left (error "Server still reports listening after close"))
    else if not gotConn then
      done (Left (error "Server never emitted connection"))
    else if not gotConnect || not gotReady then
      done (Left (error "Client never emitted connect/ready"))
    else if payload /= expected then
      done (Left (error ("Unexpected TCP payload: " <> show payload)))
    else
      done (Right unit)

  server # once_ Server.listeningH do
    isListening <- Server.listening server
    addr <- Server.addressTcp server
    case isListening, addr of
      true, Just { port, family, address } | port > 0 && family == IPv4 && address == "127.0.0.1" -> do
        socket <- Socket.createConnectionTCP { port, host: "127.0.0.1" }
        let sDuplex = Socket.toDuplex socket

        socket # once_ Socket.connectH do
          Ref.write true clientConnected
          state <- Socket.readyState socket
          rPort <- Socket.remotePort socket
          sockAddr <- Socket.address socket
          if state /= Open || rPort /= port || sockAddr.port <= 0 || sockAddr.family /= IPv4 then
            done (Left (error "Unexpected client-side socket state"))
          else
            pure unit

        socket # once_ Socket.readyH do
          Ref.write true clientReady

        sDuplex # on_ Stream.dataH \buffer -> do
          chunk <- toString UTF8 buffer
          Ref.modify_ (_ <> chunk) received

        sDuplex # once_ Stream.endH do
          Server.close server

        sDuplex # once_ Stream.errorH \err ->
          done (Left err)
      _, _ -> do
        Server.close server
        done (Left (error "Server did not report expected listening TCP address"))

  Server.listenTcp server { port: 0, host: "127.0.0.1" }
  pure nonCanceler
