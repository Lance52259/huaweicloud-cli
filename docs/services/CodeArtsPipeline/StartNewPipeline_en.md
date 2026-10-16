# StartNewPipeline

Execute Pipeline

- Service: CodeArtsPipeline (CodeArtsPipeline)
- API Version: v2
- Request: `POST /v3/pipelines/{{pipeline_id}}/start`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --pipeline_id
    required    string    path    Pipeline ID
  --build_params.[N].name
    optional    string    body    **Definition:**
    Build parameter name.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --build_params.[N].value
    optional    string    body    **Definition:**
    Build parameter value.
    **Constraints**:
    N/A
    **Value range**:
    Max. 8,192 characters.
    **Default value**:
    N/A
```

## Examples

```bash
hcloud CodeArtsPipeline StartNewPipeline --cli-profile=profileName --pipeline_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  build_id
    string    **Definition:**
    Pipeline execution ID.
    **Value range**:
    The value consists of 32 characters, including digits and letters.
  pipeline_id
    string    **Definition:**
    Pipeline ID.
    **Value range**:
    The value consists of 32 characters, including digits and letters.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "build_id": "11",
  "pipeline_id": "8ea695be977c4556bde87f28bdcc33b3"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DEVCP.00000001",
  "error_msg": "The format of message is error"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
