# ShowConnectionStatistics

This API is used to query the number of connections from each client to DDS DB instances.

- Service: DDS (DDS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/conn-statistics`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Specifies the instance ID, which can be obtained by calling the API for querying instances and details. If you do not have an instance, you can call the API used for creating an instance.
  --node_id
    optional    string    query    Specifies the node ID.
    - If this parameter is left blank, the number of connections of all nodes that can be connected in the instance is queried.
```

## Examples

```bash
hcloud DDS ShowConnectionStatistics --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total_connections
    integer    Indicates the total number of connections, including internal and external connections.
  total_inner_connections
    integer    Indicates the total number of internal connections.
  total_outer_connections
    integer    Indicates the total number of external connections.
  inner_connections.[N].client_ip
    string    Indicates the IP address of the client connected to the instance or node.
  inner_connections.[N].count
    integer    Indicates the number of connections corresponding to the IP address.
  outer_connections.[N].client_ip
    string    Indicates the IP address of the client connected to the instance or node.
  outer_connections.[N].count
    integer    Indicates the number of connections corresponding to the IP address.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "inner_connections": [
    {
      "client_ip": "10.10.10.24",
      "count": 9
    },
    {
      "client_ip": "9.3.185.42",
      "count": 6
    },
    {
      "client_ip": "10.10.4.156",
      "count": 3
    }
  ],
  "outer_connections": [
    {
      "client_ip": "10.10.10.25",
      "count": 11
    },
    {
      "client_ip": "9.3.185.46",
      "count": 8
    },
    {
      "client_ip": "10.10.4.157",
      "count": 4
    }
  ],
  "total_connections": 75,
  "total_inner_connections": 50,
  "total_outer_connections": 25
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
