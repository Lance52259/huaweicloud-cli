# ListScriptJobBatches

Query:Batch List
Return: batch index, batch label

- Service: COC (COC)
- API Version: v1
- Request: `GET /v1/job/script/orders/{{execute_uuid}}/batches`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Language
    optional    string    header    Internationalization flag. zh-cn indicates Chinese, and en-us indicates English.
  --x-project-id
    optional    string    header    Project ID. One project corresponds to one region.
  --x-user-profile
    optional    string    header    IAM5.0 user information
  --execute_uuid
    required    string    path    Execution ID of a script service ticket, which is obtained from the response bodies of executeJobScript and ListJobScriptOrders.
```

## Examples

1. Run `hcloud COC ListScriptJobBatches --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud COC ListScriptJobBatches --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "execute_uuid": "value"
  }
}
```

```bash
hcloud COC ListScriptJobBatches --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  data.[N].batch_index
    integer    Batch index, starting from 1.
  data.[N].total_instances
    integer    Number of instance nodes in a batch
  data.[N].rotation_strategy
    string    Suspension and resumption policy
  data.[N].properties
    string    Batch label:
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": [
    {
      "batch_index": 1,
      "rotation_strategy": "CONTINUE",
      "total_instances": 1
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
