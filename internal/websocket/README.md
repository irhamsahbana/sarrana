# Event messages

## Events that can be sent from server to client

### When server receives a ping event from client

```json
{
    "event": "pong",
}
```

### When server can't parse the event message

```json
{
    "event": "parse-error",
    "message": "Error while parsing your event message"
}
```

### When server validates the event message and it's invalid

```json
{
    "event": "validation-error",
    "message": "Your event payload is invalid",
    "errors": {
        "field": [
            "error message"
        ]
    }
}
```

### When a user joins a chat group

```json
{
    "event": "chat-group-user-join",
    "data": {
        "user_id": "SOMEULIDKEY",
        "name": "John Doe"
    }
}
```

### When a user left a chat group

```json
{
    "event": "chat-group-user-left",
    "data": {
        "user_id": "SOMEULIDKEY",
        "name": "John Doe"
    }
}
```

### When a user receives a message from a chat group

```json
{
    "event": "chat-group-user-receive-message",
    "data": {
        "id": "SOMEULIDKEY",
        "user_id": "SOMEULIDKEY",
        "name": "John Doe",
        "profile_picture_url": "https://example.com/profile.jpg",
        "message": "Hello, how are you?",
        "created_at": "2021-01-01T00:00:00Z"
    }
}
```

## Events that can be sent from client to server

### When user sends a ping event

```json
{
    "event": "ping",
}
```

### When user sends a message to a chat group

```json
{
    "event": "chat-group-user-send-message",
    "data": {
        "message": "Hello, how are you?",
    }
}
```
