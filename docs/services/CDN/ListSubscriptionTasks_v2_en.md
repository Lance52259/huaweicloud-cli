# ListSubscriptionTasks

This API is used to query operations report subscription tasks by page.

- Service: CDN (CDN)
- API Version: v2
- Request: `GET /v1/cdn/statistics/subscription-tasks`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --limit
    optional    integer    query    **Definition**
    Number of records displayed on each page.
    **Constraints**
    N/A
    **Range**
    0�C100
    **Default Value**
    5
    > If this parameter is left empty or set to **0**, the default value is used.
  --offset
    optional    integer    query    **Definition**
    Offset.
    > It indicates the point from which the query starts.
    
    **Constraints**
    N/A
    **Range**
    The offset must be greater than or equal to 0.
    **Default Value**
    0
```

## Examples

```bash
hcloud CDN ListSubscriptionTasks/v2 --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": [
    {
      "create_time": 1675134803874,
      "domain_name": "www.test1.com",
      "emails": "a****@email.com",
      "id": 101,
      "name": "CDN daily report",
      "period_type": 0,
      "report_type": "0",
      "update_time": 1675134803874
    }
  ],
  "total": 1
}
```
### Error response example (HTTP default)

```json
{
  "error": {
    "error_code": "CDN.0001",
    "error_msg": "Parameter error."
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
