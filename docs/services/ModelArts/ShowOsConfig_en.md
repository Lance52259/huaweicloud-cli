# ShowOsConfig

This API is used to obtain the configuration parameters of ModelArts OS, such as network CIIDR and user resource quota. This API is used when you need to query the network configuration, resource allocation, or system management of ModelArts OS. Before using this API, ensure that you have the permission to access ModelArts OS and the service is running properly. After the query, the configuration parameters are returned for future resource planning and system optimization. If you do not have the required permission, the service is unavailable, or the request parameter is invalid, the API will return an error message.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `GET /v1/{{project_id}}/os-user-config`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
```

## Examples

```bash
hcloud ModelArts ShowOsConfig --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  networkCidrs.[N]
    array<string>    **Definition**: Network configuration item.
  networkQuota
    integer    **Definition**: Quota of the number of networks that can be created.
    **Range**: N/A
  poolQuota
    integer    **Definition**: Quota of the number of resource pools that can be created.
    **Range**: N/A
  poolHighAvailable
    boolean    **Definition**: Whether resource pools with high availability can be created in the current environment or region
    **Range**
    - **true**: supported
    - **false**: not supported
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "networkCidrs": [
    "192.168.0.0/24",
    "172.16.31.0/16"
  ],
  "networkQuota": 15,
  "poolHighAvailable": true,
  "poolQuota": 15
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
