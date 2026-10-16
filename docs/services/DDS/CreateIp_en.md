# CreateIp

This API is used to enable the IP addresses of shard or config nodes.

- Service: DDS (DDS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/create-ip`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Specifies the instance ID, which can be obtained by calling the API for querying instances and details. If you do not have an instance, you can call the API used for creating an instance.
  --password
    required    string    body    Specifies the password for enabling this function for a cluster.
    
    This password cannot be changed. Exercise caution when performing this operation.
  --type
    required    string    body    Specifies the type of the object for which the IP address is to be enabled.
    - To enable IP addresses for shard nodes, set the value to shard.
    - To enable IP addresses for config nodes, set the value to config.
  --target_id
    optional    string    body    Specifies the ID of the group whose IP addresses are to be enabled.
      - For shard nodes, the value is the shard ID.
      - For config nodes, the value is the config ID.
      - If this parameter is left blank, enable all IP addresses of the same node type in the instance.
    Caution:
      1. If the IP address is enabled for the first time, leave this parameter empty.
      2. If the IP address is enabled, this parameter cannot be delivered repeatedly.
```

## Examples

1. Run `hcloud DDS CreateIp --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DDS CreateIp --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "password": "value",
    "target_id": "value",
    "type": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DDS CreateIp --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
