# UntagDevice

This API is used by an application to unbind tags from a specific resource. Currently, only devices can be tagged.

- Service: IoTDA (IoTDA)
- API Version: v5
- Request: `POST /v5/iot/{{project_id}}/tags/unbind-resource`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --Instance-Id
    optional    string    header    **Parameter description**: instance ID. This parameter is required only when the API is called from the management plane in the physical multi-tenant scenario. You can log in to the IoTDA console and choose **Overview** in the navigation pane to view the instance ID.
  --resource_id
    required    string    body    **Parameter description**: ID of the resource that tags are to be bound to. For example, if **resource_type** is set to **device**, set this parameter to the device ID.
    **Value**: The value can contain a maximum of 128 characters. Only letters, digits, underscores (_), and hyphens (-) are allowed.
  --resource_type
    required    string    body    **Parameter description**: type of the resource that tags are to be bound to.
    **Options**:
    - **device**: device.
  --tag_keys.[N]
    required    array<string>    body    Tag key, which is unique for a resource.
```

## Examples

1. Run `hcloud IoTDA UntagDevice --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IoTDA UntagDevice --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "resource_id": "value",
    "resource_type": "value",
    "tag_keys": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud IoTDA UntagDevice --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  
    string    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
