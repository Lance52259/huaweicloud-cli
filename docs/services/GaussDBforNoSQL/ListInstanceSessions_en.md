# ListInstanceSessions

This API is used to obtain instance sessions.

- Service: GaussDBforNoSQL (GaussDBforNoSQL)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/sessions`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    **Definition**
    Instance ID
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --node_id
    optional    string    query    **Definition**
    Node ID
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

```bash
hcloud GaussDBforNoSQL ListInstanceSessions --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  node_sessions.[N].node_id
    string    **Definition**
    Node ID
    **Range**
    N/A
  node_sessions.[N].sessions.[N].addr
    string    **Definition**
    IP address and port of a client
    **Range**
    N/A
  node_sessions.[N].sessions.[N].age
    string    **Definition**
    Connection duration (seconds)
    **Range**
    N/A
  node_sessions.[N].sessions.[N].cmd
    string    **Definition**
    Last executed command
    **Range**
    N/A
  node_sessions.[N].sessions.[N].db
    string    **Definition**
    ID of a database that is being used by a client
    **Range**
    N/A
  node_sessions.[N].sessions.[N].fd
    string    **Definition**
    File descriptor for sockets
    **Range**
    N/A
  node_sessions.[N].sessions.[N].id
    string    **Definition**
    Session ID
    **Range**
    N/A
  node_sessions.[N].sessions.[N].idle
    string    **Definition**
    Idle duration (seconds)
    **Range**
    N/A
  node_sessions.[N].sessions.[N].multi
    string    **Definition**
    Number of commands executed in a transaction
    **Range**
    N/A
  node_sessions.[N].sessions.[N].name
    string    **Definition**
    Connection name
    **Range**
    N/A
  node_sessions.[N].sessions.[N].psub
    string    **Definition**
    Number of subscribed modes
    **Range**
    N/A
  node_sessions.[N].sessions.[N].sub
    string    **Definition**
    Number of subscribed channels
    **Range**
    N/A
  node_sessions.[N].total_count
    integer    **Definition**
    Total number of sessions
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "node_sessions": [
    {
      "node_id": "8436a91546294036b75931e879882200in06",
      "sessions": [
        {
          "addr": "127.0.0.1:8080",
          "age": 8888581,
          "cmd": "get",
          "db": 0,
          "fd": 1311,
          "id": 54487,
          "idle": 8888581,
          "multi": -1,
          "name": "cli",
          "psub": 0,
          "sub": 0
        }
      ],
      "total_count": 1
    },
    {
      "node_id": "8123sa46294daw13def423fw79882200in06",
      "sessions": [
        {
          "addr": "127.0.0.1:8080",
          "age": 3124124,
          "cmd": "get",
          "db": 0,
          "fd": 1312,
          "id": 54488,
          "idle": 4414141,
          "multi": -1,
          "name": "cli",
          "psub": 0,
          "sub": 0
        }
      ],
      "total_count": 1
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
