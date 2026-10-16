# BatchCreatePublicZonesTask

This API is used to submit the task for creating public zones in batches and return the task ID.

**[Public zones are global resources. Select the CN North-Beijing4 (cn-north-4) region.](tag:hws)**
**[Public zones are global resources. Select the AP-Singapore (ap-southeast-3) region.](tag:hws_hk)**

- Service: DNS (DNS)
- API Version: v2
- Request: `POST /v2.1/operation-task/batch-create-zone`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --zone_names.[N]
    required    array<string>    body    **Definition**
    Domain name.
    **Constraints**
    N/A
    **Range**
    Enter multiple labels separated by periods (.). Use only letters, digits, and hyphens (-). Do not start or end with a hyphen (-). Max label length: 63 characters. Max total: 254 characters.
    **Default Value**
    N/A
  --enterprise_project_id
    optional    string    body    **Definition**
    The ID of the enterprise project to which the zone belongs. This parameter filters the zones under an enterprise project.
    **Constraints**
    N/A
    **Range**
    The value is **0** or a string that contains a maximum of 36 characters in UUID format with hyphens (-). **0** indicates the default enterprise project.
    **Default Value**
    N/A
```

## Examples

1. Run `hcloud DNS BatchCreatePublicZonesTask --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DNS BatchCreatePublicZonesTask --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "enterprise_project_id": "value",
    "zone_names": [
      {}
    ]
  }
}
```

```bash
hcloud DNS BatchCreatePublicZonesTask --cli-profile=profileName --cli-jsonInput=request.json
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
