# ShowPipelineGroupTree

Show Pipeline Group Tree

- Service: CodeArtsPipeline (CodeArtsPipeline)
- API Version: v2
- Request: `GET /v5/{{project_id}}/api/pipeline-group/tree`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
```

## Examples

```bash
hcloud CodeArtsPipeline ShowPipelineGroupTree --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "children": null,
    "create_time": 1698487536000,
    "creator": "847a5317086c41798469d0868535943a",
    "domain_id": "ce8df55870164338a72d7e828a966a2a",
    "id": "894daf0db79c4ccb839490770fa06596",
    "name": "Group22",
    "ordinal": 2,
    "parent_id": "",
    "path_id": "894daf0db79c4ccb839490770fa06596",
    "project_id": "d80a8a6530324b7bac972cbb8a9f28ec",
    "update_time": null,
    "updater": null
  },
  {
    "children": null,
    "create_time": 1698487008000,
    "creator": "847a5317086c41798469d0868535943a",
    "domain_id": "ce8df55870164338a72d7e828a966a2a",
    "id": "2ca78947b25847a9ab68a07d8ef1347b",
    "name": "Group11",
    "ordinal": 1,
    "parent_id": "",
    "path_id": "2ca78947b25847a9ab68a07d8ef1347b",
    "project_id": "d80a8a6530324b7bac972cbb8a9f28ec",
    "update_time": null,
    "updater": null
  },
  {
    "children": [
      {
        "children": null,
        "create_time": 1698487527000,
        "creator": "847a5317086c41798469d0868535943a",
        "domain_id": "ce8df55870164338a72d7e828a966a2a",
        "id": "d805c90bf99049d3a49e83d2024df6b8",
        "name": "Group3",
        "ordinal": 1,
        "parent_id": "58d55f8a646443a984e7399632b3963e",
        "path_id": "58d55f8a646443a984e7399632b3963e.d805c90bf99049d3a49e83d2024df6b8",
        "project_id": "d80a8a6530324b7bac972cbb8a9f28ec",
        "update_time": 1698487868000,
        "updater": "847a5317086c41798469d0868535943a"
      },
      {
        "children": [
          {
            "children": null,
            "create_time": 1698487502000,
            "creator": "847a5317086c41798469d0868535943a",
            "domain_id": "ce8df55870164338a72d7e828a966a2a",
            "id": "1b80aa3df0984e9caffefdc4e557524e",
            "name": "Group4",
            "ordinal": 2,
            "parent_id": "ebb779b3b9f742e181b1f6829fa1aca0",
            "path_id": "58d55f8a646443a984e7399632b3963e.ebb779b3b9f742e181b1f6829fa1aca0.1b80aa3df0984e9caffefdc4e557524e",
            "project_id": "d80a8a6530324b7bac972cbb8a9f28ec",
            "update_time": null,
            "updater": null
          },
          {
            "children": null,
            "create_time": 1698486710000,
            "creator": "847a5317086c41798469d0868535943a",
            "domain_id": "ce8df55870164338a72d7e828a966a2a",
            "id": "6bc8a3cda52c41fe84d71c9ff86161ea",
            "name": "Group3",
            "ordinal": 1,
            "parent_id": "ebb779b3b9f742e181b1f6829fa1aca0",
            "path_id": "58d55f8a646443a984e7399632b3963e.ebb779b3b9f742e181b1f6829fa1aca0.6bc8a3cda52c41fe84d71c9ff86161ea",
            "project_id": "d80a8a6530324b7bac972cbb8a9f28ec",
            "update_time": null,
            "updater": null
          }
        ],
        "create_time": 1698485344000,
        "creator": "847a5317086c41798469d0868535943a",
        "domain_id": "ce8df55870164338a72d7e828a966a2a",
        "id": "ebb779b3b9f742e181b1f6829fa1aca0",
        "name": "Group",
        "ordinal": 0,
        "parent_id": "58d55f8a646443a984e7399632b3963e",
        "path_id": "58d55f8a646443a984e7399632b3963e.ebb779b3b9f742e181b1f6829fa1aca0",
        "project_id": "d80a8a6530324b7bac972cbb8a9f28ec",
        "update_time": null,
        "updater": null
      }
    ],
    "create_time": 1698484566000,
    "creator": "847a5317086c41798469d0868535943a",
    "domain_id": "ce8df55870164338a72d7e828a966a2a",
    "id": "58d55f8a646443a984e7399632b3963e",
    "name": "G2",
    "ordinal": 0,
    "parent_id": "",
    "path_id": "58d55f8a646443a984e7399632b3963e",
    "project_id": "d80a8a6530324b7bac972cbb8a9f28ec",
    "update_time": 1698485674000,
    "updater": "847a5317086c41798469d0868535943a"
  }
]
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
