# BatchCreatePublicipTags

Create tags for a specified EIP in batches.

- Service: EIP (EIP)
- API Version: v2
- Request: `POST /v2.0/{{project_id}}/publicips/{{publicip_id}}/tags/action`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --publicip_id
    required    string    path    Resource ID
  --action
    required    string    body    Operation
     create: Create
     If action is set to create, the tag value is mandatory.
  --tags.[N].key
    required    string    body    Tag name. The value cannot be left blank, can contain up to 36 characters, including letters, digits, underscores (_), and hyphens (-). Each tag key of a resource must be unique.
  --tags.[N].value
    required    string    body    List of values. The value can contain up to 43 characters, including letters, digits, underscores (_), periods (.), and hyphens (-).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud EIP BatchCreatePublicipTags/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud EIP BatchCreatePublicipTags/v2 --skeleton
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
    "publicip_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud EIP BatchCreatePublicipTags/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
