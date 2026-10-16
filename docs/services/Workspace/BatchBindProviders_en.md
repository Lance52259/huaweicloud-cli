# BatchBindProviders

Binds providers to a specified model group in batches.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v3/ai-agents/model-groups/{{group_id}}/providers/batch`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --group_id
    required    string    path    Model group ID.
  --provider_ids.[N]
    required    array<string>    body    Provider ID list.
```

## Examples

1. Run `hcloud Workspace BatchBindProviders --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace BatchBindProviders --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "provider_ids": [
      {}
    ]
  },
  "path": {
    "group_id": "value"
  }
}
```

```bash
hcloud Workspace BatchBindProviders --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total number of items.
  success_count
    integer    Number of successful items.
  failed_count
    integer    Number of failed items.
  failed_details.[N].provider_id
    string    Provider ID.
  failed_details.[N].error_code
    string    Error code.
  failed_details.[N].error_msg
    string    Error information.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "failed_count": 1,
  "failed_details": [
    {
      "error_code": "WKS.00312004",
      "error_msg": "Provider group association already exists",
      "provider_id": "provider-uuid-003"
    }
  ],
  "success_count": 2,
  "total": 3
}
```
### Successful response example (HTTP 207)

```json
{
  "failed_count": 1,
  "failed_details": [
    {
      "error_code": "WKS.00312004",
      "error_msg": "Provider group association already exists",
      "provider_id": "provider-uuid-002"
    }
  ],
  "success_count": 2,
  "total": 3
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
