# UpdateTransactionSplitStatus

This API is used to enable or disable transaction splitting for a proxy instance.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/proxy/transaction-split`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language.
  --instance_id
    required    string    path    Instance ID.
  --proxy_id_list.[N]
    required    array<string>    body    Database proxy list of the instance. Only one proxy instance is supported.
  --transaction_split
    required    string    body    Whether to enable or disable transaction splitting. Value: **ON** or **OFF**.
```

## Examples

1. Run `hcloud GaussDB UpdateTransactionSplitStatus --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB UpdateTransactionSplitStatus --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "proxy_id_list": [
      {}
    ],
    "transaction_split": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDB UpdateTransactionSplitStatus --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    Workflow ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "11921bf5-f286-45ee-ab35-12a3d4084c57"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
