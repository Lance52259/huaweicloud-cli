# ListInstancesSessionStatistics

Queries session statistics on an instance node.

- Service: GaussDBforNoSQL (GaussDBforNoSQL)
- API Version: v3
- Request: `GET /v3/{{project_id}}/redis/nodes/{{node_id}}/session-statistics`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --node_id
    required    string    path    Node ID.
```

## Examples

```bash
hcloud GaussDBforNoSQL ListInstancesSessionStatistics --cli-profile=profileName --project_id=value --node_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  active_connection_count
    integer    active_connection_count
  top_dbs
    array    IP address of the client connected to each database on a node and the number of connections connected to the node by the IP address.  The number of connections from the top 10 to the top 10 in descending order of the number of connections.  The maximum number of connections is 10.
  top_dbs.connection_count
    integer    Number of client connections.
  top_dbs.db
    string    Redis database ID.
  top_source_ips
    array    Total number of client connections connected to a node.  Top 10 connections are obtained in descending order, and a maximum of 10 connections are displayed.  IP addresses and total number of connections of clients are displayed.
  top_source_ips.client_ip
    string    IP address of the client.
  top_source_ips.connection_count
    integer    Number of client connections.
  total_connection_count
    integer    Total number of client connections.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "active_connection_count": 5,
  "top_dbs": [
    {
      "connection_count": 10,
      "db": 12
    }
  ],
  "top_source_ips": [
    {
      "client_ip": "127.0.0.1",
      "connection_count": 10
    }
  ],
  "total_connection_count": 10
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
