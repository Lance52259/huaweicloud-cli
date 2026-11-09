# BatchDeleteTags

This API is used to batch delete tags from a specified instance.

- Service: DRS (DRS)
- API Version: v5
- Request: `POST /v5/{{project_id}}/{{resource_type}}/{{resource_id}}/tags/delete`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type.
  --resource_id
    required    string    path    Resource ID, that is, the DRS task ID.
  --resource_type
    required    string    path    Resource type.
    **migration**: real-time migration.
    **sync**: real-time synchronization.
    **cloudDataGuard**: real-time disaster recovery.
    **subscription**: data subscription.
    **backupMigration**: backup migration.
    - **replay**: traffic replay.
  --tags.[N].key
    required    string    body    Tag key.
    - Contains 1 to 128 Unicode characters.
    - Contains letters, digits, spaces, and the following special characters: _.:=+-@. However, it cannot start or end with a space, or start with **_sys_**.
  --tags.[N].value
    optional    string    body    Tag value. This parameter is optional for deleting a tag.
    - Contains up to 255 Unicode characters.
    - Contains letters, digits, spaces, and the following special characters: _.:=+-@
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DRS BatchDeleteTags/v5 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DRS BatchDeleteTags/v5 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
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
hcloud DRS BatchDeleteTags/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 204) fields:

```text
  
    object    Missing response body.
```

## Output Examples

### Successful response example (HTTP 204)

```json
{}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
