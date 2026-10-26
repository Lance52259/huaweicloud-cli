# DeleteTag

This API is used to delete a resource tag. This API is a historical API. You are advised to use the APIs described in "Deleting a Tag from a Cloud Connection" and "Deleting a Tag from a Bandwidth Package".

- Service: CC (CC)
- API Version: v2
- Request: `DELETE /v3/{{domain_id}}/ccaas/{{resource_type}}/{{resource_id}}/tags/{{tag_key}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    required    string    path    Account ID.
  --resource_id
    required    string    path    Resource ID.
  --resource_type
    required    string    path    Resource type.
    
    - **cloud-connection**: cloud connection
    - **bandwidth-package**: bandwidth package
  --tag_key
    required    string    path    Key of the tag to be deleted.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CC DeleteTag/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CC DeleteTag/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "domain_id": "value",
    "resource_id": "value",
    "resource_type": "value",
    "tag_key": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CC DeleteTag/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
