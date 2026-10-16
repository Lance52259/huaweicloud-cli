# NovaListServerGroups

This API is used to query ECS groups.

- Service: ECS (ECS)
- API Version: v2
- Request: `GET /v2.1/{{project_id}}/os-server-groups`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --OpenStack-API-Version
    optional    string    header    API with a microversion
```

## Examples

```bash
hcloud ECS NovaListServerGroups --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  server_groups.[N].id
    string    Specifies the ECS group UUID.
  server_groups.[N].name
    string    Specifies the ECS group name.
  server_groups.[N].members.[N]
    array<string>    Specifies the ECSs in an ECS group.
  server_groups.[N].metadata.{*}
    string    Specifies the ECS group metadata.
  server_groups.[N].policies.[N]
    array<string>    Specifies the policies associated with the ECS group. Options:
    anti-affinity: ECSs in this group must be deployed on different hosts.
    affinity: ECSs in this group must be deployed on the same host.
    soft-anti-affinity: ECSs in this group are deployed on different hosts if possible. If the ECSs cannot be deployed on different hosts, deploy them based on the actual condition for successful ECS creation.
    soft-affinity: ECSs in this group are deployed on the same host if possible. If the ECSs cannot be deployed on the same host, deploy them based on the actual condition for successful ECS creation.
    NOTE:
    Only anti-affinity policies are supported. You are not advised to use other policies. If other policies are used, creating the ECS group will fail.
  server_groups.[N].project_id
    string    Specifies the tenant ID in UUID format for the ECS group.
    
    This parameter is supported in microversion 2.13 and later.
  server_groups.[N].user_id
    string    Specifies the user ID in UUID format for the ECS group. This parameter is supported in microversion 2.13 and later.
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
      ],
      "project_id": "9c53a566cb3443ab910cf0daebca90c4"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
