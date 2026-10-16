# PublishApiToInstance

Publish the API Only published APIs can be called. You can choose to publish an API to a specified gateway.
- Shared version, which must be sent to the shared version of API Gateway.
- Exclusive: You can choose to send APIs to API Gateway Exclusive, ROMA-APIC, or not to publish the gateway as required.
If the initiator of the release request is not the reviewer, the API reviewer needs to review the application.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `POST /v1/{{project_id}}/service/apis/{{api_id}}/instances/{{instance_id}}/publish`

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
  --api_id
    required    string    path    API ID.
  --instance_id
    required    string    path    Cluster ID.
  --apig_instance_id
    optional    string    body    Gateway instance ID
  --apig_type
    optional    string    body    Gateway type
  --group_id_in_apig
    optional    string    body    Gateway group ID
  --roma_app_id
    optional    string    body    ID of the ROMA gateway integrated app
```

## Examples

1. Run `hcloud DataArtsStudio PublishApiToInstance --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio PublishApiToInstance --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "apig_instance_id": "value",
    "apig_type": "value",
    "group_id_in_apig": "value",
    "roma_app_id": "value"
  },
  "path": {
    "api_id": "value",
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DataArtsStudio PublishApiToInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Error response example (HTTP 400)

```json
{
  "error_code": "DLS.1000",
  "error_msg": "process failed"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
