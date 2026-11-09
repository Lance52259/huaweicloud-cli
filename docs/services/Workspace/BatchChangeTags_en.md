# BatchChangeTags

Adds or deletes tags in batches for a specified desktop. If a to-be-created tag has the same key as an existing tag, the tag will be created and overwrite the existing one. If the tag to be deleted does not exist, the deletion is considered successful.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v2/{{project_id}}/desktops/{{desktop_id}}/tags/action`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --desktop_id
    required    string    path    Desktop ID.
  --action
    optional    string    body    Operation string **create** or **delete**.
  --sys_tags.[N].key
    optional    string    body    Key of a tag, which cannot be empty and can contain a maximum of 128 Unicode characters. A key can contain letters, digits, spaces, and special characters (_.:=+-@), but cannot start or end with a space or start with **_sys_**.
  --sys_tags.[N].value
    optional    string    body    Value of a tag, which can contain a maximum of 43 Unicode characters. A value can contain letters, digits, spaces, and special characters (_.:=+-@), but cannot start or end with a space.
  --tags.[N].key
    optional    string    body    Key of a tag, which cannot be empty and can contain a maximum of 128 Unicode characters. A key can contain letters, digits, spaces, and special characters (_.:=+-@), but cannot start or end with a space or start with **_sys_**.
  --tags.[N].value
    optional    string    body    Value of a tag, which can contain a maximum of 43 Unicode characters. A value can contain letters, digits, spaces, and special characters (_.:=+-@), but cannot start or end with a space.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace BatchChangeTags --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace BatchChangeTags --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "action": "string",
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
    "desktop_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace BatchChangeTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
