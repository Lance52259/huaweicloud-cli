# PublishApiToInstance

Publish the API Only published APIs can be called. You can choose to publish an API to a specified gateway.
- Shared version, which must be sent to the shared version of API Gateway.
- Exclusive: You can choose to send APIs to API Gateway Exclusive, ROMA-APIC, or not to publish the gateway as required.
If the initiator of the release request is not the reviewer, the API reviewer needs to review the application.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `POST /v1/{{project_id}}/service/apis/{{api_id}}/instances/{{instance_id}}/publish`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio PublishApiToInstance --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio PublishApiToInstance --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "apig_instance_id": "APIG",
    "apig_type": "APIG",
    "group_id_in_apig": "d1a3400bbe04457587bc32293e7b7c80",
    "roma_app_id": "value"
  },
  "path": {
    "api_id": "value",
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DataArtsStudio PublishApiToInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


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
