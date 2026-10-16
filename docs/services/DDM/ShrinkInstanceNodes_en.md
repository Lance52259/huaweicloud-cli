# ShrinkInstanceNodes

This API is used to remove nodes from a specified DDM instance.

- Service: DDM (DDM)
- API Version: v1
- Request: `POST /v2/{{project_id}}/instances/{{instance_id}}/action/reduce`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    DDM instance ID.
  --node_number
    required    integer    body    Number of the nodes to be removed. The maximum value is the instance nodes minus 1.
  --group_id
    optional    string    body    Group ID, which specifies the node group that is scaled out. This parameter must be specified if there are more than one node group.
```

## Examples

```bash
hcloud DDM ShrinkInstanceNodes --cli-profile=profileName --project_id=value --instance_id=value --node_number=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "instanceId": "28e8841d0b9c4f6a9a30742ee60e1068in09",
  "instanceName": "BUG-ddm-fb88-test",
  "jobId": "1eb697c0-1842-43a3-8671-f562d0385cb9"
}
```
### Error response example (HTTP 400)

```json
{
  "errCode": "DBS.280001",
  "externalMessage": "Parameter error."
}
```
### Error response example (HTTP 500)

```json
{
  "errCode": "DBS.200412",
  "externalMessage": "Server failure."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
