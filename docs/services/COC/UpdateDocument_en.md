# UpdateDocument

Modifying a Custom Job.

- Service: COC (COC)
- API Version: v1
- Request: `PUT /v1/documents/{{document_id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --document_id
    required    string    path    -
  --content
    required    string    body    Job content, DSL statement. The maximum length is 64 KB.
  --name
    required    string    body    Job Name
  --description
    optional    string    body    Description
  --risk_level
    optional    string    body    Risk Level
```

## Examples

1. Run `hcloud COC UpdateDocument --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud COC UpdateDocument --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "content": "value",
    "description": "value",
    "name": "value",
    "risk_level": "value"
  },
  "path": {
    "document_id": "value"
  }
}
```

```bash
hcloud COC UpdateDocument --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  data
    string    **Definition**:
    Job ID returned by the system after a job is edited.
    **Value range**:
    N/A.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": "DM20250701180239xxxxxxx"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
