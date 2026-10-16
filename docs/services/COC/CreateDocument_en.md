# CreateDocument

Creating a Custom Job

- Service: COC (COC)
- API Version: v1
- Request: `POST /v1/documents`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --content
    required    string    body    Job content, DSL statement. The maximum length is 64 KB.
  --enterprise_project_id
    required    string    body    Enterprise project ID
  --name
    required    string    body    Job Name
  --risk_level
    required    string    body    Risk Level.
    - LOW:low.
    - MEDIUM:medium.
    - HIGH:high.
  --description
    optional    string    body    Description
  --tags.[N].key
    optional    string    body    Key of a tag
  --tags.[N].value
    optional    string    body    Tag value
```

## Examples

1. Run `hcloud COC CreateDocument --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud COC CreateDocument --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "content": "value",
    "description": "value",
    "enterprise_project_id": "value",
    "name": "value",
    "risk_level": "value",
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ]
  }
}
```

```bash
hcloud COC CreateDocument --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  data
    string    **Definition**:
    Job ID returned by the system when a job is created.
    **Value range**:
    N/A.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": "DM20250701180239xxxxx"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
