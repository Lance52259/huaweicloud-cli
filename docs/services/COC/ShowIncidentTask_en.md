# ShowIncidentTask

Query incident ticket tasks

- Service: COC (COC)
- API Version: v1
- Request: `GET /v2/incidents/{{incident_id}}/tasks`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --incident_id
    required    string    path    Incident ticket id.
```

## Examples

```bash
hcloud COC ShowIncidentTask --cli-profile=profileName --incident_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  provider_code
    string    Provider code
  error_code
    string    The response code, range 0000~9999, the value is 0 in normal cases
  error_msg
    string    Description of the request response
  data.[N].type
    string    node type
  data.[N].key
    string    node key
  data.[N].name
    string    node name
  data.[N].state
    string    node state
  data.[N].operations.[N].task_id
    string    task id
  data.[N].operations.[N].key
    string    task key
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": [
    {
      "key": "userTaskHandle1",
      "name": "Handle",
      "operations": [
        {
          "key": "commitSolution1",
          "name_cn": "Commit Solution",
          "name_en": "commitSolution1",
          "task_id": "19102976566880092186683"
        },
        {
          "key": "forwardOther1",
          "name_cn": "Forward Other",
          "name_en": "forwardOther1",
          "task_id": "19102976566880092186683"
        },
        {
          "key": "AddRemark",
          "name_cn": "Add Remark",
          "name_en": "AddRemark",
          "task_id": "19102976566880092186683"
        },
        {
          "key": "incidentChangeLevel1",
          "name_cn": "incidentChangeLevel1",
          "name_en": "incidentChangeLevel1",
          "operate_tip_zh": "For assignee only",
          "task_id": "19102976566880092186683"
        },
        {
          "key": "incidentPause",
          "name_en": "incidentPause",
          "task_id": "19102976566880092186683"
        }
      ],
      "state": "running",
      "type": "OperateNode"
    }
  ],
  "error_code": "string",
  "error_msg": "string",
  "provider_code": "string"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string",
  "provider_code": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
