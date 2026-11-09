# DeleteScalingTagInfo

Creating or deleting a tag for an AS group or AS configuration. Each AS group or AS configuration can have a maximum of 10 tags added to it.

- Service: AS (AS)
- API Version: v1
- Request: `POST 01 /autoscaling-api/v1/{{project_id}}/{{resource_type}}/{{resource_id}}/tags/action`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --resource_id
    required    string    path    Resource ID
  --resource_type
    required    string    path    Specifies the resource type. The options are as follows:
    
    scaling_group_tag: indicates that the resource type is AS groups.
    scaling_configuration_tag: indicates that the resource type is AS configurations.
  --action
    required    string    body    Specifies the operation ID. The value is case-sensitive and can be any of the following:delete: indicates deleting a tag.create: indicates creating a tag. If the same key value already exists, it will be overwritten.
  --tags.[N].key
    required    string    body    Specifies the tag key. It contains a maximum of 36 Unicode characters. It cannot be left blank (This parameter is not verified in the search process.) A maximum of 10 keys are allowed and the key cannot be left blank or an empty string. Each key must be unique.
  --tags.[N].value
    optional    string    body    Specifies tag values. A value contains a maximum of 43 Unicode characters. A key contains a maximum of 10 values. Each value of the same key must be unique.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud AS DeleteScalingTagInfo --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AS DeleteScalingTagInfo --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "action": "delete",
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
hcloud AS DeleteScalingTagInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
