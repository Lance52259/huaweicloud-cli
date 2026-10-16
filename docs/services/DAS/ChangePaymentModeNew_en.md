# ChangePaymentModeNew

Setting the payment mode

- Service: DAS (DAS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/clouddba/change-payment-mode`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id_list.[N]
    required    array<string>    body    List of instance id
  --engine_type
    optional    string    body    Engine type
  --open_dead_lock
    optional    boolean    body    Whether to open the dead lock switch
  --open_full_sql
    optional    boolean    body    Whether to open the full sql switch
  --open_lock_blocking
    optional    boolean    body    Whether to open the lock blocking switch
  --open_slow_sql
    optional    boolean    body    Whether to open the slow sql switch
  --open_transaction
    optional    boolean    body    Whether to open the transaction switch
  --payment_mode
    optional    boolean    body    true: Set to paid; false: Set to free
  --resource_type
    optional    string    body    Resource type
```

## Examples

1. Run `hcloud DAS ChangePaymentModeNew --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ChangePaymentModeNew --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "engine_type": "value",
    "instance_id_list": [
      {}
    ],
    "open_dead_lock": true,
    "open_full_sql": true,
    "open_lock_blocking": true,
    "open_slow_sql": true,
    "open_transaction": true,
    "payment_mode": true,
    "resource_type": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DAS ChangePaymentModeNew --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  success
    boolean    success
  can_set_free_time
    number    The time that can be restored to a free instance
  error_msg
    string    Error message
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "success": true
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
