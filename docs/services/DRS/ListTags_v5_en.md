# ListTags

This API is used to query the tags of all resources owned by a tenant in a specific project.

- Service: DRS (DRS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/{{resource_type}}/tags`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type.
  --resource_type
    required    string    path    Resource type.
    - **migration**: real-time migration
    - **sync**: real-time synchronization
    - **cloudDataGuard**: real-time disaster recovery
    - **subscription**: data subscription
    - **backupMigration**: backup migration
    - **replay**: workload replay
    - **verify**: verification task
```

## Examples

```bash
hcloud DRS ListTags/v5 --cli-profile=profileName --project_id=value --resource_type=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  tags.[N].key
    string    Tag key.
  tags.[N].values.[N]
    array<string>    Tag value.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "tags": [
    {
      "key": "key1",
      "values": [
        "value1",
        "value2"
      ]
    },
    {
      "key": "key2",
      "values": [
        "value1",
        "value2"
      ]
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
