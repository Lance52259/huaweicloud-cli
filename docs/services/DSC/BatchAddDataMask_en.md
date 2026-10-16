# BatchAddDataMask

This API is used to mask sensitive data.

- Service: DSC (DSC)
- API Version: v1
- Request: `POST /v1/{{project_id}}/data/mask`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --data.[N].{*}
    required    object    body    Data to be masked
  --mask_strategies.[N].algorithm
    required    string    body    Name of a sensitive data masking algorithm. For details, see "Configuring a Dynamic Sensitive Data Masking Policy" in the appendix.
  --mask_strategies.[N].name
    required    string    body    Field name, which can contain a maximum of 256 characters.
  --mask_strategies.[N].parameters.{*}
    optional    object    body    Name of a sensitive data masking algorithm. For details, see "Dynamically Configuring a Sensitive Data Masking Policy" in the appendix.
```

## Examples

1. Run `hcloud DSC BatchAddDataMask --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DSC BatchAddDataMask --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "data": [
      {
        "{*}": "value"
      }
    ],
    "mask_strategies": [
      {
        "algorithm": "value",
        "name": "value",
        "parameters": {
          "{*}": "value"
        }
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DSC BatchAddDataMask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  masked_data.[N].{*}
    object    Masked data
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "masked_data": [
    {
      "col": "target"
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DSC.00000004",
  "error_msg": "Invalid parameter"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
