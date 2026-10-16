# ListApicInstances

This API is used to obtain a gateway instance (exclusive edition).

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `GET /v1/{{project_id}}/service/apigw/instances`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    Workspace ID. For details about how to obtain the workspace ID, see [Instance ID and Workspace ID](dataartsstudio_02_0350.xml).
  --Dlm-Type
    optional    string    header    Specifies the version type of the data service. The value can be SHARED or EXCLUSIVE.
  --apig_type
    required    string    query    Specifies the type of the gateway.
  --limit
    optional    integer    query    limit.
  --offset
    optional    integer    query    offset.
```

## Examples

1. Run `hcloud DataArtsStudio ListApicInstances --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio ListApicInstances --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "apig_type": "value",
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud DataArtsStudio ListApicInstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  gateway_instances.[N].instance_id
    string    Gateway instance ID
  gateway_instances.[N].instance_name
    string    Gateway instance name
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "gateway_instances": [
    {
      "instance_id": "0ca3311f5dc941b7b3d1950d1682b646",
      "instance_name": "apigw_test_001"
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DLS.1000",
  "error_msg": "process failed"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
