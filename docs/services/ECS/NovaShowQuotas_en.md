# NovaShowQuotas

This API is used to query quotas, including ECSs, vCPUs, and memory.

This API provides the user_id parameter for obtaining the quota configuration of a specified user.

- Service: ECS (ECS)
- API Version: v2
- Request: `GET /v2.1/{{project_id}}/os-quota-sets/{{project_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --OpenStack-API-Version
    optional    string    header    API with a microversion
  --user_id
    optional    string    query    Specifies the user ID. If the specified user does not exist, the default quota in the system is returned.
```

## Examples

```bash
hcloud ECS NovaShowQuotas --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  quota_set.cores
    integer    Specifies the quantity quota of vCPUs.
  quota_set.fixed_ips
    integer    Specifies the quantity quota of fixed IP addresses. This parameter is not supported.
  quota_set.floating_ips
    integer    Specifies the quantity quota of floating IP addresses. This parameter is not supported.
  quota_set.id
    string    Specifies the project UUID.
  quota_set.injected_file_content_bytes
    integer    Specifies the size quota (bytes) of the files to be injected.
  quota_set.injected_file_path_bytes
    integer    Specifies the size quota (bytes) of the path for the files to be injected.
  quota_set.injected_files
    integer    Specifies the quantity quota of the files to be injected.
  quota_set.instances
    integer    Specifies the quantity quota of ECSs.
  quota_set.key_pairs
    integer    Specifies the quota of key pairs. This parameter is not supported.
  quota_set.metadata_items
    integer    Specifies the metadata quantity quota.
  quota_set.ram
    integer    Specifies the memory quota (MB).
  quota_set.security_group_rules
    integer    Specifies the quota of security group rules. This parameter is not supported.
  quota_set.security_groups
    integer    Specifies the quota of security groups. This parameter is not supported.
  quota_set.server_group_members
    integer    Specifies the size quota of ECS groups.
  quota_set.server_groups
    integer    Specifies the quantity quota of ECS groups.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "quota_set": {
    "cores": 20,
    "fault_domain_members": 200,
    "fixed_ips": 40,
    "floating_ips": 10,
    "id": "d9ebe43510414ef590a4aa158605329e",
    "injected_file_content_bytes": 10240,
    "injected_file_path_bytes": 255,
    "injected_files": 5,
    "instances": 20,
    "key_pairs": 100,
    "metadata_items": 128,
    "ram": 51200,
    "security_group_rules": 20,
    "security_groups": 50,
    "server_group_members": 10,
    "server_groups": 10
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
