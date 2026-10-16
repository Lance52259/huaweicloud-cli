# ShowRestorableList

This API is used to query all instances that can be restored.

- Service: GaussDBforNoSQL (GaussDBforNoSQL)
- API Version: v3
- Request: `GET /v3/{{project_id}}/backups/{{backup_id}}/restorable-instances`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --backup_id
    required    string    path    **Definition**
    Backup file ID.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --limit
    optional    integer    query    **Definition**
    Maximum records to be queried
    **Constraints**
    N/A
    **Range**
    1–100
    **Default Value**
    100
  --offset
    optional    integer    query    **Definition**
    Index offset
    **Constraints**
    The value must be greater than or equal to 0.
    **Range**
    N/A
    **Default Value**
    0
```

## Examples

```bash
hcloud GaussDBforNoSQL ShowRestorableList --cli-profile=profileName --project_id=value --backup_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "restorable_instances": [
    {
      "engine_name": "geminimongodb",
      "engine_version": "4.0.3.11",
      "instance_id": "6aef2786115341b6a18a67e0ee6ef664in10",
      "instance_mode": "ReplicaSet",
      "security_group_ids": [
        "7aa51dbf-5b63-40db-9724-dad3c4828b58"
      ],
      "subnet_ids": [
        "f1df08c5-71d1-406a-aff0-de435a51007"
      ],
      "vpc_id": "674e9b42-cd8d-4d25-a2e6-5abcc565b961"
    }
  ],
  "total_count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
