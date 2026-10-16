# ListVariableGroups

List Variable Groups

- Service: CodeArtsPipeline (CodeArtsPipeline)
- API Version: v2
- Request: `POST /v5/{{project_id}}/api/pipeline/variable/group/list`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    body    Number of records on each page.
  --name
    optional    string    body    Fuzzy search by name.
  --offset
    optional    integer    body    Offset.
```

## Examples

```bash
hcloud CodeArtsPipeline ListVariableGroups --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "limit": 5,
  "offset": 0,
  "pipeline_variable_groups": [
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
          "name": "var1",
          "sequence": 1,
          "type": "string",
          "value": "value1"
        }
      ]
    }
  ],
  "total": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
