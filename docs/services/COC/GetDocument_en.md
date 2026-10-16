# GetDocument

Querying Details About a User-defined Job

- Service: COC (COC)
- API Version: v1
- Request: `GET /v1/documents/{{document_id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --document_id
    required    string    path    Job UUID
  --document_type
    optional    string    query    Type of Job Executed
    Enumerated value:Public/PRIVATE
    The default value is Private.
  --version
    optional    string    query    Job version number. Example values are v1 and v2. If this parameter is not transferred, the latest version is queried by default.
```

## Examples

```bash
hcloud COC GetDocument --cli-profile=profileName --document_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  error_code
    string    Error Code
  error_msg
    string    Error information
  data.id
    string    Job ID
  data.document_id
    string    Job UUID
  data.name
    string    Job Name
  data.content
    string    job content, DSL statements
  data.create_time
    integer    Creation time
  data.update_time
    integer    Update Time
  data.version
    string    Job version, for example, v1
  data.creator
    string    Creator
  data.modifier
    string    Modifier
  data.enterprise_project_id
    string    Enterprise project ID
  data.versions.[N].version
    string    Version number, for example, v1
  data.versions.[N].version_uuid
    string    Version ID
  data.versions.[N].create_time
    string    Version Creation Time
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "content": "meta:\n  name: test_document\n  schemaVersion: 3\n  description: \"\"\ninputs: {}\nsteps:\n  - name: pause\n    description: pause\n    task: hwc:runbook:suspend@1.0.0\n    inputs: {}\n    outputs: []",
    "create_time": 1751364159273,
    "creator": "COC-xxxxx",
    "description": "",
    "document_id": "DM2025070118023xxxxxxxxxx",
    "enterprise_project_id": "0",
    "id": "123",
    "modifier": "COC-xxxx",
    "name": "test_document",
    "risk_level": "LOW",
    "update_time": 1751374833988,
    "version": "v2",
    "versions": [
      {
        "create_time": 1751374833988,
        "version": "v2",
        "version_uuid": "573634e7-5e69-4b4b-b4a1-b74xxxx"
      },
      {
        "create_time": 1751364159273,
        "version": "v1",
        "version_uuid": "4530982f-f60b-479e-8145-b6d3xxxx"
      }
    ]
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
