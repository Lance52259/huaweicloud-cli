# ShowQueues

ShowQueues

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `GET /v1/{{project_id}}/datamap/entities/queue`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance
    required    string    header    Instance Id
```

## Examples

```bash
hcloud DataArtsStudio ShowQueues --cli-profile=profileName --project_id=value --instance=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  data.[N]
    array<object>    dli queue info
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": [
    {
      "charging_mode": 0,
      "create_time": 1553168198000,
      "cu_count": 0,
      "default_hetu_engine_version": "2.1.0",
      "default_spark_version": "3.3.1",
      "description": "System queue for default, query on demand",
      "owner": "DLI",
      "queue_id": 0,
      "queue_name": "default",
      "queue_type": "sql",
      "resource_mode": 0,
      "support_hetu_engine_versions": [
        "2.1.0"
      ],
      "support_spark_versions": [
        "3.3.1"
      ]
    },
    {
      "charging_mode": 1,
      "create_time": 1731584646976,
      "cu_count": 16,
      "cu_spec": 16,
      "default_spark_version": "2.4.5",
      "description": "",
      "engine": "spark",
      "enterprise_project_id": "0",
      "feature": "",
      "is_restarting": false,
      "is_support_multiple_spark_driver": true,
      "labels": "",
      "max_cu_count": 16,
      "owner": "username",
      "platform": "x86_64",
      "queue_id": 95674,
      "queue_name": "dlg_query",
      "queue_resource_type": "container",
      "queue_type": "sql",
      "resource_id": "ff1f7a5c-1085-49de-8e52-501291f696a6",
      "resource_mode": 0,
      "support_spark_versions": [
        "2.4.5"
      ],
      "used_cu": 4
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
