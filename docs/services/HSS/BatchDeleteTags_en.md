# BatchDeleteTags

This API is used to delete tags in batches.

- Service: HSS (HSS)
- API Version: v5
- Request: `DELETE /v5/{{project_id}}/{{resource_type}}/{{resource_id}}/tags/delete`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --resource_id
    required    string    path    **Definition**
    Resource ID.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 128 characters.
    **Default Value**
    N/A
  --resource_type
    required    string    path    **Definition**
    Resource type defined by TMS. When HSS calls the API, the resource type is HSS.
    **Constraints**
    N/A
    **Range**
    - **hss**
    **Default Value**
    N/A
  --tags.[N].key
    required    string    body    **Definition**
    Key.
    **Constraints**
    The key cannot be empty.
    **Range**
    The value contains 1 to 128 characters.
    **Default Value**
    N/A
  --tags.[N].value
    required    string    body    **Definition**
    Value.
    **Constraints**
    N/A
    **Range**
    The value contains 1 to 128 characters.
    **Default Value**
    N/A
  --sys_tags.[N].key
    optional    string    body    **Definition**
    Key.
    **Constraints**
    The key cannot be empty.
    **Range**
    The value contains 1 to 128 characters.
    **Default Value**
    N/A
  --sys_tags.[N].value
    optional    string    body    **Definition**
    Value.
    **Constraints**
    N/A
    **Range**
    The value contains 1 to 128 characters.
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS BatchDeleteTags --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS BatchDeleteTags --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "sys_tags": [
      {
        "key": "string",
        "value": "string"
      }
    ],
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
hcloud HSS BatchDeleteTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
