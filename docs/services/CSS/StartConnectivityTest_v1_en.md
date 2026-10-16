# StartConnectivityTest

This API is used to test connectivity.

- Service: CSS (CSS)
- API Version: v1
- Request: `POST /v1.0/{{project_id}}/clusters/{{cluster_id}}/checkconnection`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Cluster ID.
  --address_and_ports.[N].address
    required    string    body    IP address or domain name.
  --address_and_ports.[N].port
    optional    integer    body    Port number.
```

## Examples

```bash
hcloud CSS StartConnectivityTest/v1 --cli-profile=profileName --project_id=value --cluster_id=value --address_and_ports.[N].address=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  result.[N].address
    string    IP address or domain name.
  result.[N].port
    integer    Port number.
  result.[N].status
    integer    Test result.
    - **1**: The connection is successful.
    - **0**: The address is unreachable.
    - **2**: The port is unreachable.
    - **3**: The domain name cannot be resolved.
    - **2**: The location is incorrect.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": [
    {
      "address": "10.0.0.83",
      "port": "9200",
      "status": 1
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
