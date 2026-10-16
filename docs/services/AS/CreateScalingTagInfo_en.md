# CreateScalingTagInfo

This API is used to create or delete a tag.

Each AS group can have a maximum of 10 tags added to it.

- Service: AS (AS)
- API Version: v1
- Request: `POST /autoscaling-api/v1/{{project_id}}/{{resource_type}}/{{resource_id}}/tags/action`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --resource_id
    required    string    path    Resource ID
  --resource_type
    required    string    path    Specifies the resource type. The option is as follows:
    
    scaling_group_tag: indicates that the resource type is AS groups.
  --action
    required    string    body    Specifies the operation ID. The value is case-sensitive and can be any of the following:delete: indicates deleting a tag.create: indicates creating a tag. If the same key value already exists, it will be overwritten.
  --tags.[N].key
    required    string    body    Specifies the tag key. It contains a maximum of 36 Unicode characters. It cannot be left blank (This parameter is not verified in the search process.) A maximum of 10 keys are allowed and the key cannot be left blank or an empty string. Each key must be unique.
  --tags.[N].value
    optional    string    body    Specifies tag values. A value contains a maximum of 43 Unicode characters. A key contains a maximum of 10 values. Each value of the same key must be unique.
```

## Examples

1. Run `hcloud AS CreateScalingTagInfo --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AS CreateScalingTagInfo --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "action": "value",
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ]
  },
  "path": {
    "project_id": "value",
    "resource_id": "value",
    "resource_type": "value"
  }
}
```

```bash
hcloud AS CreateScalingTagInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
