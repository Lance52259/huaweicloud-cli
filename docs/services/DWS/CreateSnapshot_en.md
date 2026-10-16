# CreateSnapshot

This API is used to create snapshots for a specified cluster.

- Service: DWS (DWS)
- API Version: v2
- Request: `POST /v1.0/{{project_id}}/snapshots`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --snapshot.cluster_id
    required    string    body    ID of the cluster for which you want to create a snapshot.
  --snapshot.name
    required    string    body    Snapshot name, which must be unique and start with a letter. It consists of 4 to 64 characters, which are case-insensitive and contain letters, digits, hyphens (-),and underscores (_) only.
  --snapshot.description
    optional    string    body    Snapshot description.If no value is specified,the description is empty.Enter a maximum of 256 characters.The following special characters are not allowed: !<>=&"
```

## Examples

```bash
hcloud DWS CreateSnapshot --cli-profile=profileName --project_id=value --snapshot.cluster_id=value --snapshot.name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  snapshot.id
    string    Snapshot ID
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "snapshot": {
    "id": "2a4d0f86-67cd-408a-8b66-017454fb7793"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
