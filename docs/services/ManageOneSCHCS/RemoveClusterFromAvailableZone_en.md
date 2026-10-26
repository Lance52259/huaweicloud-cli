# RemoveClusterFromAvailableZone

Disassociate the cluster from the AZ.


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `DELETE /rest/orchestration/v3.0/fcserviceaccess/clusters/{{id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Language
    optional    string    header    Indicates the language information.
  --id
    required    string    path    Indicates the cluster ID.
  --available_zone_id
    required    string    query    Indicates the AZ ID.
```

## Examples

```bash
hcloud ManageOneSCHCS RemoveClusterFromAvailableZone --cli-profile=profileName --id=value --available_zone_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "task_id": "5e36b994-fa91-4ae8-b177-483074c04b35"
}
```

## Common Error Codes

No built-in error code data for this service.
