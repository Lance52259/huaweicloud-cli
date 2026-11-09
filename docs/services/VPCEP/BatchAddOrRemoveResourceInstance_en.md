# BatchAddOrRemoveResourceInstance

This API is used to batch add or delete tags to and from a specified VPC endpoint service or VPC endpoint.
 - A resource can have up to 10 tags.

- Service: VPCEP (VPCEP)
- API Version: v1
- Request: `POST /v1/{{project_id}}/{{resource_type}}/{{resource_id}}/tags/action`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VPCEP BatchAddOrRemoveResourceInstance --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VPCEP BatchAddOrRemoveResourceInstance --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "action": "create",
    "tags": [
      {
        "key": "string",
        "value": "string"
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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud VPCEP BatchAddOrRemoveResourceInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
