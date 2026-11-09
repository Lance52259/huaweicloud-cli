# BatchTagAction

This API is used to add or delete tags of a specified DB instance in batches.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/tags/action`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language.
  --instance_id
    required    string    path    Instance ID.
  --action
    required    string    body    Action. Value:
    - **create**: Tags are added.
    - **delete**: Tags are deleted.
  --tags.[N].key
    required    string    body    Tag key. It contains a maximum of 36 Unicode characters and cannot be null, an empty string, or a space. 
    Character set: 0-9, A-Z, a-z, hyphens (-), underscores (_), and periods (.).
  --tags.[N].value
    optional    string    body    Tag value. It can contain up to 43 Unicode characters. It cannot be null, an empty string, or spaces.
    Character set: 0-9, A-Z, a-z, hyphens (-), underscores (_), and periods (.).
    - This parameter is mandatory when **action** is set to **create**. 
    - If **action** is set to **delete** and this parameter is specified, data is deleted by key-value. If this parameter is not specified, data is deleted by key.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDB BatchTagAction --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB BatchTagAction --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "action": "string",
    "tags": [
      {
        "key": "string",
        "value": "string"
      }
    ]
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDB BatchTagAction --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
