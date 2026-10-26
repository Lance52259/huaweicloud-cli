# ListInstancesSession

Obtains the node session list.

- Service: GaussDBforNoSQL (GaussDBforNoSQL)
- API Version: v3
- Request: `GET /v3/{{project_id}}/redis/nodes/{{node_id}}/sessions`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --node_id
    required    string    path    Node ID.
  --addr_prefix
    optional    string    query    Indicates the prefix matching character string of the client address.  A complete address consists of an IP address and a port number.  If this parameter is not transferred, all records are queried by default.
  --limit
    optional    integer    query    Number of pages to be queried in pagination mode.  If this parameter is not transferred, 50 instance node connection records are displayed on each page by default. A maximum of 100 instance node connection records are supported.
  --offset
    optional    integer    query    Index position and offset. The value is greater than or equal to 0.  If this parameter is not transferred, the default query offset is 0, indicating that the query starts from the latest instance node connection.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforNoSQL ListInstancesSession --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforNoSQL ListInstancesSession --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "node_id": "value",
    "project_id": "value"
  },
  "query": {
    "addr_prefix": "value",
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDBforNoSQL ListInstancesSession --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  sessions
    array    Specifies the instance session details list.
  sessions.addr
    string    IP address and port number of the client.
  sessions.age
    string    Connected duration in seconds.
  sessions.cmd
    string    Indicates the last command executed.
  sessions.db
    string    ID of the database being used by the client.
  sessions.fd
    string    The file descriptor used by the socket.
  sessions.id
    string    Session ID.
  sessions.idle
    string    Idle duration in seconds.
  sessions.multi
    string    Number of commands executed in a transaction.
  sessions.name
    string    Connection name.
  sessions.psub
    string    Number of subscribed patterns.
  sessions.sub
    string    Number of subscribed channels.
  total_count
    integer    Total number of sessions that meet the query conditions.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "sessions": [
    {
      "addr": "127.0.0.1:8080",
      "age": 8888581,
      "cmd": "get",
      "db": 0,
      "fd": 1311,
      "id": 254487,
      "idle": 8888581,
      "multi": -1,
      "name": "cli",
      "psub": 0,
      "sub": 0
    }
  ],
  "total_count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
