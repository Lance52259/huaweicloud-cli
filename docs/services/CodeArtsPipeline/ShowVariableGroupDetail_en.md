# ShowVariableGroupDetail

Show Variable Group Detail

- Service: CodeArtsPipeline (CodeArtsPipeline)
- API Version: v2
- Request: `GET /v5/{{project_id}}/api/pipeline/variable/group/{{id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --id
    required    string    path    Variable Group ID
```

## Examples

```bash
hcloud CodeArtsPipeline ShowVariableGroupDetail --cli-profile=profileName --project_id=value --id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  create_time
    integer    **Definition:**
    Creation time.
    **Value range**:
    N/A
  creator_id
    string    **Definition:**
    Creator ID.
    **Value range**:
    The value consists of 32 characters, including digits and letters.
  creator_name
    string    **Definition:**
    Creator name.
    **Value range**:
    N/A
  description
    string    **Definition:**
    Parameter group description.
    **Value range**:
    N/A
  domain_id
    string    **Definition:**
    Tenant ID.
    **Value range**:
    The value consists of 32 characters, including digits and letters.
  id
    string    **Definition:**
    Parameter group name.
    **Value range**:
    N/A
  name
    string    **Definition:**
    Parameter group name.
    **Value range**:
    N/A
  project_id
    string    **Definition:**
    Project name.
    **Value range**:
    N/A
  related_pipelines
    array    **Definition:**
    Associated pipeline.
    **Value range**:
    N/A
  related_pipelines.id
    string    **Definition:**
    Pipeline ID.
    **Value range**:
    The value consists of 32 characters, including digits and letters.
  related_pipelines.name
    string    **Definition:**
    Pipeline name.
    **Value range**:
    N/A
  update_time
    integer    **Definition:**
    Update time.
    **Value range**:
    N/A
  updater_id
    string    **Definition:**
    Editor ID
    **Value range**:
    The value consists of 32 characters, including digits and letters.
  updater_name
    string    **Definition:**
    Editor name.
    **Value range**:
    N/A
  variables
    array    **Definition:**
    Parameter list.
    **Value range**:
    N/A
  variables.description
    string    **Definition:**
    Description.
    **Value range**:
    N/A
  variables.is_secret
    boolean    **Definition:**
    Whether the parameter is private.
    **Value range**:
    - **true**: The parameter is private.
    - **false**: The parameter is not private.
  variables.name
    string    **Definition:**
    Parameter name.
    **Value range**:
    N/A
  variables.sequence
    integer    **Definition:**
    Sequence number of a parameter.
    **Value range**:
    N/A
  variables.type
    string    **Definition:**
    Parameter type.
    **Value range**:
    N/A
  variables.value
    string    **Definition:**
    Default parameter value.
    **Value range**:
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "create_time": 1718957748000,
  "creator_id": "05d8ca972f114765a8984795a8aa4d41",
  "creator_name": "north-5",
  "description": "",
  "domain_id": "4b267c81b33648d982e5c2067e4c77b9",
  "id": "e9b95653dd854146b9ff48d33c2d9d66",
  "name": 121212,
  "project_id": "e2e18230a85d4d6ab0b56cb6d2246c18",
  "related_pipelines": [
    {
      "id": "0747d5a7099e45f69dc1d099945909a9",
      "name": "cloudtest"
    }
  ],
  "update_time": 1718958969000,
  "updater_id": "05d8ca972f114765a8984795a8aa4d41",
  "updater_name": "north-5",
  "variables": [
    {
      "description": "",
      "is_secret": false,
      "name": 12,
      "sequence": 1,
      "type": "string",
      "value": 12
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
