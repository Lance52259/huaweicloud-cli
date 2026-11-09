# BatchCreateDeleteTags

This API is used to add or delete tags in batches. This API is a historical API. You are advised to use the APIs described in "Adding a Tag to a Cloud Connection", "Adding a Tag to a Bandwidth Package", "Deleting a Tag from a Cloud Connection", and "Deleting a Tag from a Bandwidth Package".

- Service: CC (CC)
- API Version: v2
- Request: `POST /v3/{{domain_id}}/ccaas/{{resource_type}}/{{resource_id}}/tags/action`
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
  --action
    optional    string    body    Operation to be performed. - **create**: To add a tag. - **delete**: To delete a tag.
  --tags.[N].key
    optional    string    body    Tag key.
  --tags.[N].value
    optional    string    body    Tag value.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CC BatchCreateDeleteTags/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CC BatchCreateDeleteTags/v2 --skeleton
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
    "domain_id": "value",
    "resource_id": "value",
    "resource_type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CC BatchCreateDeleteTags/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
