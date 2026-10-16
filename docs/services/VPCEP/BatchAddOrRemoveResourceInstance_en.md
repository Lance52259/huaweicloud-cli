# BatchAddOrRemoveResourceInstance

This API is used to batch add or delete tags to and from a specified VPC endpoint service or VPC endpoint.
 - A resource can have up to 10 tags.

- Service: VPCEP (VPCEP)
- API Version: v1
- Request: `POST /v1/{{project_id}}/{{resource_type}}/{{resource_id}}/tags/action`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --resource_id
    required    string    path    Indicates the resource ID, endpoint service ID, or endpoint ID.
  --resource_type
    required    string    path    Specifies the resource type. The type is endpoint_service or endpoint.
  --action
    required    string    body    Specifies the operation to be performed, which only can be
    - **create**
    - **delete**
  --tags.[N].key
    optional    string    body    Specifies the tag key. A key can contain up to 128 Unicode characters.
    The key must comply with the tag key configuration requirements.
  --tags.[N].value
    optional    string    body    Specifies the tag value. **value** is mandatory when **action** is set to **create**. Each value can contain a maximum of 255 Unicode characters. If **value** is specified, tags are deleted by key and value. If **value** is not specified, tags are deleted by key. The tag value must comply with the tag value configuration requirements.
```

## Examples

1. Run `hcloud VPCEP BatchAddOrRemoveResourceInstance --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VPCEP BatchAddOrRemoveResourceInstance --skeleton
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
hcloud VPCEP BatchAddOrRemoveResourceInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
