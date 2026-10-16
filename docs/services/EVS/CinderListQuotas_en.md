# CinderListQuotas

This API is used to query the details of tenant quotas.

- Service: EVS (EVS)
- API Version: v2
- Request: `GET /v2/{{project_id}}/os-quota-sets/{{target_project_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --target_project_id
    required    string    path    ID of the target project. Set this parameter to the value of **project_id**.
  --usage
    required    string    query    Whether to query quota details. Only value **True** is supported currently.
```

## Examples

```bash
hcloud EVS CinderListQuotas --cli-profile=profileName --project_id=value --target_project_id=value --usage=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  quota_set.backup_gigabytes.in_use
    integer    The used quota.
  quota_set.backup_gigabytes.limit
    integer    The maximum quota.
  quota_set.backup_gigabytes.reserved
    integer    The reserved field.
  quota_set.backups.in_use
    integer    The used quota.
  quota_set.backups.limit
    integer    The maximum quota.
  quota_set.backups.reserved
    integer    The reserved field.
  quota_set.gigabytes.in_use
    integer    The used quota.
  quota_set.gigabytes.limit
    integer    The maximum quota.
  quota_set.gigabytes.reserved
    integer    The reserved field.
  quota_set.id
    string    The project ID.
  quota_set.snapshots.in_use
    integer    The used quota.
  quota_set.snapshots.limit
    integer    The maximum quota.
  quota_set.snapshots.reserved
    integer    The reserved field.
  quota_set.volumes.in_use
    integer    The used quota.
  quota_set.volumes.limit
    integer    The maximum quota.
  quota_set.volumes.reserved
    integer    The reserved field.
  quota_set.gigabytes_SATA.in_use
    integer    The used quota.
  quota_set.gigabytes_SATA.limit
    integer    The maximum quota.
  quota_set.gigabytes_SATA.reserved
    integer    The reserved field.
  quota_set.snapshots_SATA.in_use
    integer    The used quota.
  quota_set.snapshots_SATA.limit
    integer    The maximum quota.
  quota_set.snapshots_SATA.reserved
    integer    The reserved field.
  quota_set.volumes_SATA.in_use
    integer    The used quota.
  quota_set.volumes_SATA.limit
    integer    The maximum quota.
  quota_set.volumes_SATA.reserved
    integer    The reserved field.
  quota_set.gigabytes_SAS.in_use
    integer    The used quota.
  quota_set.gigabytes_SAS.limit
    integer    The maximum quota.
  quota_set.gigabytes_SAS.reserved
    integer    The reserved field.
  quota_set.snapshots_SAS.in_use
    integer    The used quota.
  quota_set.snapshots_SAS.limit
    integer    The maximum quota.
  quota_set.snapshots_SAS.reserved
    integer    The reserved field.
  quota_set.volumes_SAS.in_use
    integer    The used quota.
  quota_set.volumes_SAS.limit
    integer    The maximum quota.
  quota_set.volumes_SAS.reserved
    integer    The reserved field.
  quota_set.gigabytes_SSD.in_use
    integer    The used quota.
  quota_set.gigabytes_SSD.limit
    integer    The maximum quota.
  quota_set.gigabytes_SSD.reserved
    integer    The reserved field.
  quota_set.snapshots_SSD.in_use
    integer    The used quota.
  quota_set.snapshots_SSD.limit
    integer    The maximum quota.
  quota_set.snapshots_SSD.reserved
    integer    The reserved field.
  quota_set.volumes_SSD.in_use
    integer    The used quota.
  quota_set.volumes_SSD.limit
    integer    The maximum quota.
  quota_set.volumes_SSD.reserved
    integer    The reserved field.
  quota_set.gigabytes_ESSD.in_use
    integer    The used quota.
  quota_set.gigabytes_ESSD.limit
    integer    The maximum quota.
  quota_set.gigabytes_ESSD.reserved
    integer    The reserved field.
  quota_set.snapshots_ESSD.in_use
    integer    The used quota.
  quota_set.snapshots_ESSD.limit
    integer    The maximum quota.
  quota_set.snapshots_ESSD.reserved
    integer    The reserved field.
  quota_set.volumes_ESSD.in_use
    integer    The used quota.
  quota_set.volumes_ESSD.limit
    integer    The maximum quota.
  quota_set.volumes_ESSD.reserved
    integer    The reserved field.
  quota_set.gigabytes_GPSSD.in_use
    integer    The used quota.
  quota_set.gigabytes_GPSSD.limit
    integer    The maximum quota.
  quota_set.gigabytes_GPSSD.reserved
    integer    The reserved field.
  quota_set.snapshots_GPSSD.in_use
    integer    The used quota.
  quota_set.snapshots_GPSSD.limit
    integer    The maximum quota.
  quota_set.snapshots_GPSSD.reserved
    integer    The reserved field.
  quota_set.volumes_GPSSD.in_use
    integer    The used quota.
  quota_set.volumes_GPSSD.limit
    integer    The maximum quota.
  quota_set.volumes_GPSSD.reserved
    integer    The reserved field.
  quota_set.per_volume_gigabytes.in_use
    integer    The used quota.
  quota_set.per_volume_gigabytes.limit
    integer    The maximum quota.
  quota_set.per_volume_gigabytes.reserved
    integer    The reserved field.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "quota_set": {
    "backup_gigabytes": {
      "in_use": 51,
      "limit": 5120,
      "reserved": 0
    },
    "backups": {
      "in_use": 10,
      "limit": 100,
      "reserved": 0
    },
    "gigabytes": {
      "in_use": 2792,
      "limit": 42790,
      "reserved": 0
    },
    "gigabytes_SAS": {
      "in_use": 21,
      "limit": -1,
      "reserved": 0
    },
    "gigabytes_SATA": {
      "in_use": 168,
      "limit": -1,
      "reserved": 0
    },
    "gigabytes_SSD": {
      "in_use": 1085,
      "limit": -1,
      "reserved": 0
    },
    "id": "cd631140887d4b6e9c786b67a6dd4c02",
    "snapshots": {
      "in_use": 6,
      "limit": 10,
      "reserved": 0
    },
    "snapshots_SAS": {
      "in_use": 0,
      "limit": -1,
      "reserved": 0
    },
    "snapshots_SATA": {
      "in_use": 0,
      "limit": -1,
      "reserved": 0
    },
    "snapshots_SSD": {
      "in_use": 0,
      "limit": -1,
      "reserved": 0
    },
    "volumes": {
      "in_use": 108,
      "limit": -1,
      "reserved": 0
    },
    "volumes_SAS": {
      "in_use": 2,
      "limit": -1,
      "reserved": 0
    },
    "volumes_SATA": {
      "in_use": 8,
      "limit": -1,
      "reserved": 0
    },
    "volumes_SSD": {
      "in_use": 28,
      "limit": -1,
      "reserved": 0
    }
  }
}
```
### Error response example (HTTP 400)

```json
{
  "error": {
    "code": "XXX",
    "message": "XXXX"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
