# UpdateToPeriod

RDS instance on-demand to period

- Service: RDS (RDS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/to-period`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    required    string    header    Language
  --instance_id
    required    string    path    Instance ID
  --period_num
    required    integer    body    period num.
  --period_type
    required    string    body    period type. MONTH/YEAR
  --auto_pay_policy
    optional    string    body    is auto pay. YES/NO, default is NO.
  --auto_renew_policy
    optional    string    body    is auto renew. YES/NO, default is NO.
```

## Examples

1. Run `hcloud RDS UpdateToPeriod --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS UpdateToPeriod --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "auto_pay_policy": "value",
    "auto_renew_policy": "value",
    "period_num": 1,
    "period_type": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud RDS UpdateToPeriod --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "order_id": "CS2408170728W40QZ"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DBS.200005",
  "error_msg": "Parameter error"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
