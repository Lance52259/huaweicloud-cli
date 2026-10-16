# ShowPipelineTemplateDetail

Querying Template Details

- Service: CodeArtsPipeline (CodeArtsPipeline)
- API Version: v2
- Request: `GET /v5/{{tenant_id}}/api/pipeline-templates/{{template_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --template_id
    required    string    path    The template ID.
  --tenant_id
    required    string    path    TenantID
```

## Examples

```bash
hcloud CodeArtsPipeline ShowPipelineTemplateDetail --cli-profile=profileName --template_id=value --tenant_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "create_time": 1673495851000,
  "creator_id": "5ffd41c9df9d4506862ce27e209bb106",
  "definition": "{\"stages\":[{\"name\":\"stage_1\",\"sequence\":\"0\",\"jobs\":[{\"stage_id\":1673495831907,\"identifier\":\"16734958501367554c26c-561b-4831-a906-e88316c8e674\",\"name\":\"new task\",\"depends_on\":[],\"timeout\":\"\",\"timeout_unit\":\"\",\"steps\":[],\"exec_type\":\"AGENTLESS_JOB\",\"sequence\":0}],\"identifier\":\"0\",\"pre\":[{\"task\":\"official_devcloud_autoTrigger\",\"sequence\":0}],\"post\":null,\"depends_on\":[],\"run_always\":false}]}",
  "description": "",
  "domain_id": "70ffec613024477bbaf266128bd9778d",
  "icon": null,
  "id": "deb18013bb6c4659b160b15fd7468644",
  "is_collect": null,
  "is_show_source": true,
  "is_system": false,
  "language": "none",
  "manifest_version": "3.0",
  "name": "new-20230112115711",
  "region": "cn-north-5",
  "update_time": 1673495851000,
  "updater_id": "5ffd41c9df9d4506862ce27e209bb106",
  "variables": []
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
