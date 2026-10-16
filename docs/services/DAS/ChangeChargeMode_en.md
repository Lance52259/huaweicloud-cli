# ChangeChargeMode

Setting the payment mode

- Service: DAS (DAS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/cloud-dba/change-payment-mode`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language
  --datastore_type
    required    string    body    datastore type
  --instance_id_list.[N]
    required    array<string>    body    List of Instance id
  --payment_mode
    optional    boolean    body    true: Set to paid; false: Set to free
```

## Examples

1. Run `hcloud DAS ChangeChargeMode --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ChangeChargeMode --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "datastore_type": "value",
    "instance_id_list": [
      {}
    ],
    "payment_mode": true
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DAS ChangeChargeMode --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  success
    boolean    whether success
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
