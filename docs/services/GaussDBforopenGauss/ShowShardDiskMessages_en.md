# ShowShardDiskMessages

This API is used to query shard storage information.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/shard-volume-usage`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    **Definition**:
    Language.
    **Constraints**:
    N/A
    **Range**:
    - zh-cn
    - en-us
    
    **Default Value**:
    en-us
  --instance_id
    required    string    path    **Definition**:
    Instance ID, this parameter is the unique identifier for the instance created by the user.
    **Constraints**:
    N/A
    **Range**:
    Can only consist of English letters and numbers, with a length of 36 characters.
    **Default Value**:
    N/A
```

## Examples

```bash
hcloud GaussDBforopenGauss ShowShardDiskMessages --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  group_disk_infos.[N].group_id
    string    **Definition**：
    Shard group ID.
    **Range**：
    N/A
  group_disk_infos.[N].name
    string    **Definition**：
    Shard name.
    **Range**：
    N/A
  group_disk_infos.[N].used
    number    **Definition**：
    Shard storage usage.
    **Range**：
    N/A
  group_disk_infos.[N].total
    number    **Definition**：
    Shard storage size.
    **Range**：
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "group_disk_infos": [
    {
      "group_id": "3254324325234dkjlwerj",
      "name": "name",
      "total": 100,
      "used": 10.2
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
