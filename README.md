# 🎥 Real-Time Streaming Service (WebRTC)

Servicio de **streaming en tiempo real** basado en **WebRTC**, diseñado para comunicaciones de baja latencia entre clientes, utilizando un **Signaling Server en Go**, soporte de **TURN/STUN**, y autenticación segura mediante **JWT**.

---

## 🚀 Overview

Este proyecto implementa una solución completa para establecer conexiones **peer-to-peer (P2P)** entre clientes, permitiendo transmisión de video/audio en tiempo real.

Incluye:

- Signaling Server (WebSocket)
- Autenticación con JWT
- NAT traversal con TURN/STUN
- Soporte para múltiples clientes por sala
- Arquitectura desacoplada y escalable

---

## 🧱 Arquitectura

```
Client (Host / Viewer)
        |
        | WebSocket (JWT)
        v
Signaling Server (Go) ---- Redis (Pub/Sub)
        |
        | WebRTC (SDP + ICE)
        v
Peer-to-Peer Connection
        |
        | (Fallback)
        v
TURN Server (coturn)
```

---

## 🧩 Componentes

### 🔹 Signaling Server

- Implementado en **Go**
- Comunicación vía **WebSocket**
- Funciones:
  - Intercambio de `offer`, `answer`, `ICE candidates`
  - Gestión de salas (rooms)
  - Validación de JWT
  - Control de roles

---

### 🔹 TURN / STUN

- Servidor: **coturn**
- Permite:
  - Conexión en redes restringidas
  - Traversal de NAT
- Usado como fallback cuando P2P falla

---

### 🔹 Redis (Opcional pero recomendado)

- Pub/Sub para escalar signaling
- Permite múltiples instancias del servidor

---

### 🔹 Clientes

- Web / React Native / cualquier cliente WebRTC
- Roles:
  - `host`: inicia stream
  - `viewer`: consume stream

---

## 🔐 Seguridad

- Autenticación mediante JWT
- Validación en el handshake WebSocket
- Claims recomendados:

```json
{
  "user_id": "uuid",
  "room": "room_id",
  "role": "host|viewer",
  "exp": 1710000000
}
```

- Tokens de corta duración (5–10 minutos)

---

## 🔄 Flujo de conexión

1. Cliente obtiene JWT desde backend
2. Se conecta al signaling:
   ```
   ws://localhost:8080/ws?token=JWT
   ```
3. Validación del token
4. Host envía `offer`
5. Viewer responde con `answer`
6. Intercambio de ICE candidates
7. Se establece conexión P2P
8. Si falla → uso de TURN

---

## 📡 Protocolo de mensajes

**Offer**
```json
{
  "type": "offer",
  "sdp": "..."
}
```

**Answer**
```json
{
  "type": "answer",
  "sdp": "..."
}
```

**ICE Candidate**
```json
{
  "type": "ice-candidate",
  "candidate": {}
}
```

---

## 🧪 Configuración WebRTC (cliente)

```javascript
const pc = new RTCPeerConnection({
  iceServers: [
    { urls: "stun:stun.l.google.com:19302" },
    {
      urls: "turn:localhost:3478",
      username: "user",
      credential: "pass"
    }
  ]
});
```

---

## 🐳 Docker Setup

```yaml
version: '3.8'

services:
  signaling:
    build: .
    container_name: signaling
    ports:
      - "8080:8080"
    depends_on:
      - redis

  redis:
    image: redis:7

  coturn:
    image: coturn/coturn
    network_mode: "host"
```

---

## ⚙️ Variables de entorno

```env
JWT_SECRET=your_secret
REDIS_URL=redis://localhost:6379

TURN_URL=turn:localhost:3478
TURN_USER=user
TURN_PASSWORD=pass
```

---

## 📊 Características

- 🔴 Baja latencia (WebRTC)
- 🔐 Seguridad con JWT
- 🔄 Escalable (Redis Pub/Sub)
- 🌐 NAT traversal (TURN/STUN)
- 🎯 Arquitectura desacoplada
- 🧩 Soporte multi-room

---

## ⚠️ Limitaciones

- WebRTC es P2P → no guarda video
- No incluye SFU/MCU (no multipunto nativo)
- TURN puede incrementar costos

---

## 🔮 Roadmap

- [ ] Implementar TURN REST (credenciales dinámicas)
- [ ] Soporte para múltiples viewers por host
- [ ] Integración con SFU (mediasoup / Janus)
- [ ] Grabación de streams
- [ ] Métricas y monitoreo

---

## 🛠️ Tecnologías

- **Go** (Golang)
- **WebRTC**
- **Redis**
- **coturn**
- **Docker**

---

## 📄 Licencia

MIT
