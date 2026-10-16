# BatchTagAction

This API is used to add or delete tags in batches.

- Service: DRS (DRS)
- API Version: v5
- Request: `POST /v5/{{project_id}}/jobs/{{resource_type}}/{{job_id}}/tags/action`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type.
  --job_id
    required    string    path    Task ID.
  --resource_type
    required    string    path    Resource type.
    **migration**: real-time migration.
    **sync**: real-time synchronization.
    **cloudDataGuard**: real-time disaster recovery.
    **subscription**: data subscription.
    **backupMigration**: backup migration.
    **replay**: traffic replay.
  --action
    required    string    body    Operator (case-sensitive). Possible values are:
    - "create"
    - "delete"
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

1. Run `hcloud DRS BatchTagAction/v5 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DRS BatchTagAction/v5 --skeleton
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
    "job_id": "value",
    "project_id": "value",
    "resource_type": "value"
  }
}
```

```bash
hcloud DRS BatchTagAction/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
