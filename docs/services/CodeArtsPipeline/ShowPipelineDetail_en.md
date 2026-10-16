# ShowPipelineDetail

Querying pipeline details

- Service: CodeArtsPipeline (CodeArtsPipeline)
- API Version: v2
- Request: `GET /v5/{{project_id}}/api/pipelines/{{pipeline_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --pipeline_id
    required    string    path    Pipeline ID
```

## Examples

```bash
hcloud CodeArtsPipeline ShowPipelineDetail --cli-profile=profileName --project_id=value --pipeline_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "component_id": "",
  "create_time": 1676116509000,
  "creator_id": "847a5317086c41798469d0868535943a",
  "creator_name": "Cloud Pipeline",
  "definition": "{\"stages\":[{\"name\":\"Stage_1\",\"sequence\":\"0\",\"jobs\":[{\"id\":\"\",\"stage_id\":1677035050256,\"identifier\":\"167703505025720bcc960-2929-457f-91e5-9099556cc478\",\"name\":\"delay_execution\",\"depends_on\":[],\"timeout\":\"\",\"timeout_unit\":\"\",\"steps\":[{\"name\":\"DelayExecute\",\"task\":\"official_devcloud_delay\",\"sequence\":0,\"inputs\":[{\"key\":\"timer_type\",\"value\":\"delay\"},{\"key\":\"delay_time\",\"value\":10},{\"key\":\"scheduled_time\",\"value\":\"\"},{\"key\":\"time_zone\",\"value\":\"China Standard Time\"}],\"business_type\":\"Normal\",\"runtime_attribution\":\"agentless\",\"identifier\":\"1677035056887f508df54-eff9-4f47-b67d-0629917599e9\",\"multi_step_editable\":0,\"official_task_version\":\"0.0.3\"}],\"exec_type\":\"AGENTLESS_JOB\",\"sequence\":0,\"pipeline_id\":\"62bc8c36ab1a4ef9831df98e88c33c69\"}],\"identifier\":\"0\",\"pre\":[{\"task\":\"official_devcloud_autoTrigger\",\"sequence\":0}],\"post\":null,\"depends_on\":[],\"run_always\":false,\"pipeline_id\":\"62bc8c36ab1a4ef9831df98e88c33c69\"}]}",
  "deleted": false,
  "description": "",
  "detail_url": "https://devcloud.cn-north-7.ulanqab.huawei.com/cicd/project/f83ef803e04e4fe8834ddaf18ffd9d8f/pipeline/detail/9777b6f14dca47ab8e411512b8301698?from=in-project\u0026v=1",
  "domain_id": "ce8df55870164338a72d7e828a966a2a",
  "from_source": 0,
  "group_id": null,
  "group_name": null,
  "id": "9777b6f14dca47ab8e411512b8301698",
  "is_collect": true,
  "is_publish": false,
  "manifest_version": "3.0",
  "modify_url": "https://devcloud.cn-north-7.ulanqab.huawei.com/cicd/project/f83ef803e04e4fe8834ddaf18ffd9d8f/pipeline/modify/9777b6f14dca47ab8e411512b8301698?from=in-project\u0026v=1",
  "name": "pipeline-20230222110358",
  "origin_id": null,
  "project_id": "f83ef803e04e4fe8834ddaf18ffd9d8f",
  "project_name": null,
  "region": "cn-north-7",
  "repo_properties": null,
  "schedules": [
    {
      "days_of_week": [
        2,
        3,
        4,
        5,
        6
      ],
      "enable": true,
      "fixed_time": "11:05",
      "name": "schedules1",
      "time_zone": "China Standard Time",
      "type": "fixed",
      "uuid": "38e10252a4ea48c594f744bb4fc1411c"
    }
  ],
  "sources": [
    {
      "params": {
        "alias": "_003_003.jar",
        "artifact_type": "generic",
        "artifact_type_name": null,
        "branch_filter": "",
        "directory": "003",
        "directory_id": "134e39620bee49e9bcbf6738d9bd8355",
        "organization": "",
        "package_name": "003.jar",
        "source_system": null,
        "version": "",
        "version_strategy": "latest"
      },
      "type": "artifact"
    }
  ],
  "subject_id": "9777b6f14dca47ab8e411512b8301698",
  "triggers": [],
  "update_time": 1690785914000,
  "updater_id": "847a5317086c41798469d0868535943a",
  "variables": []
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
