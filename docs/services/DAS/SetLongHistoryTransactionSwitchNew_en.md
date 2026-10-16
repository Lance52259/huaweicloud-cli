# SetLongHistoryTransactionSwitchNew

set long historical transaction switch

- Service: DAS (DAS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/transaction/{{instance_id}}/set-long-history-transaction-switch`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID
  --engine_type
    required    string    body    database type
  --switch_on
    required    boolean    body    switch status
  --threshold
    required    integer    body    threshold
```

## Examples

1. Run `hcloud DAS SetLongHistoryTransactionSwitchNew --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS SetLongHistoryTransactionSwitchNew --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "engine_type": "value",
    "switch_on": true,
    "threshold": 1
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DAS SetLongHistoryTransactionSwitchNew --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  success
    boolean    whether successful
  status
    integer    status value
  error_msg
    string    error information
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "error_msg": "string",
  "status": 0,
  "success": true
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
