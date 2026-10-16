# CreatePipelineGroup

Create Pipeline Group

- Service: CodeArtsPipeline (CodeArtsPipeline)
- API Version: v2
- Request: `POST /v5/{{project_id}}/api/pipeline-group/create`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --name
    required    string    body    **Definition:**
    Pipeline group name.
    **Constraints**:
    N/A
    **Value range**:
    The value consists of 1 to 128 characters and cannot be all whitespace.
    **Default value**:
    N/A
  --project_id
    required    string    body    **Definition:**
    CodeArts project ID.
    **Constraints**:
    N/A
    **Value range**:
    The value consists of 32 characters, including digits and letters.
    **Default value**:
    N/A
  --parent_id
    optional    string    body    **Definition:**
    Parent group ID.
    **Constraints**:
    N/A
    **Value range**:
    The value consists of 32 characters, including digits and letters. If no parent group is specified, the value is an empty string.
    **Default value**:
    Empty string.
```

## Examples

```bash
hcloud CodeArtsPipeline CreatePipelineGroup --cli-profile=profileName --project_id=value --name=value --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "children": null,
  "create_time": null,
  "creator": "847a5317086c41798469d0868535943a",
  "domain_id": "ce8df55870164338a72d7e828a966a2a",
  "id": "58d55f8a646443a984e7399632b3963e",
  "name": "G1",
  "ordinal": 0,
  "parent_id": "",
  "path_id": "58d55f8a646443a984e7399632b3963e",
  "project_id": "d80a8a6530324b7bac972cbb8a9f28ec",
  "update_time": null,
  "updater": null
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
