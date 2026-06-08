# Rest API for events

## Endpoints

### Get a list of available events
    - Method: Get
    - URI: /events

### Get a list of available events
    - Method: Get
    - URI: /events/<id>

### Create a new bookable event (authenticated) (JWT)
    - Method: Post
    - URI: /events

### Update an event (authenticated) (creator only) (JWT)
    - Method: Put
    - URI: /events/<id>

### Delete an event (authenticated) (creator only) (JWT)
    - Method: Delete
    - URI: /events/<id>

### Create a new User
    - Method: Post
    - URI: /signup

### Authenticate the user (Create Auth token)
    - Method: Post
    - URI: /login

### Register user for event (authenticated) (JWT)
    - Method: Post
    - URI: /events/<id>/register

### Cancel registration (authenticated) (JWT)
    - Method: Delete
    - URI: /events/<id>/register

### List all users
    - Method: Get
    - URI: /users
