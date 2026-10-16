# ShowServerGroup

This API is used to query details bout an ECS group.

- Service: ECS (ECS)
- API Version: v2
- Request: `GET /v1/{{project_id}}/cloudservers/os-server-groups/{{server_group_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --server_group_id
    required    string    path    Specifies an ECS group UUID.
```

## Examples

```bash
hcloud ECS ShowServerGroup --cli-profile=profileName --project_id=value --server_group_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  server_group.id
    string    Specifies an ECS group UUID.
  server_group.members.[N]
    array<string>    Specifies the ECS contained in an ECS group.
  server_group.metadata.{*}
    string    Specifies the ECS group metadata.
  server_group.name
    string    Specifies the ECS group name.
  server_group.policies.[N]
    array<string>    Specifies the policies associated with the ECS group.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "server_groups": [
    {
      "id": "616fb98f-46ca-475e-917e-2563e5a8cd19",
      "members": [],
      "metadata": {},
      "name": "test",
      "policies": [
        "anti-affinity"
      ]
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
