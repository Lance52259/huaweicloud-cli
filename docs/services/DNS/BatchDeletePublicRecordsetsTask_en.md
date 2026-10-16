# BatchDeletePublicRecordsetsTask

This API is used to submit the task for deleting record sets from public zones in batches and return the task ID.

**[Public zones are global resources. Select the CN North-Beijing4 (cn-north-4) region.](tag:hws)**
**[Public zones are global resources. Select the AP-Singapore (ap-southeast-3) region.](tag:hws_hk)**

- Service: DNS (DNS)
- API Version: v2
- Request: `POST /v2.1/operation-task/batch-delete-recordset`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --recordset_name_prefixes.[N]
    required    array<string>    body    **Definition**
    The name of the record set.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --zone_names.[N]
    required    array<string>    body    **Definition**
    The zone that hosts the record set.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

1. Run `hcloud DNS BatchDeletePublicRecordsetsTask --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DNS BatchDeletePublicRecordsetsTask --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "recordset_name_prefixes": [
      {}
    ],
    "zone_names": [
      {}
    ]
  }
}
```

```bash
hcloud DNS BatchDeletePublicRecordsetsTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 202) fields:

```text
  task_id
    string    **Definition**
    ID of the batch operation task.
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "task_id": "97a820bba45f04abba75f9f82525fb11"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
