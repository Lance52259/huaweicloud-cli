# CreateEp

Create a enterprise project.

call the sample for curl:
```
curl -v -H "Content-Type:application/json" -H "x-auth-token: ******" -X POST -d "{json}" "https://ip:port/v1.0/enterprise-projects"
```

|SLA Item|Definition|
|Request success rate| >= 99.9%|
|Availability|Tier1|
|Data consistency|They are finally consistent. Inconsistency duration is less than 1 minute.|
|Throughput|60 times/minute|
|Throughput|10 times/second|
|TP50 request latency|1500 ms|
|TP99.9 request latency|3000 ms|


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `POST /v1.0/enterprise-projects`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --name
    required    string    body    The value can contain 1 to 64 characters consisting of letters, digits, underscores (_), and hyphens (-). The name cannot be changed to default (case insensitive), and must be unique in the domain.
  --project_id
    required    string    body    Resource set. The value can contain 1 to 36 characters, including only lowercase letters, digits, and hyphens (-).
  --description
    optional    string    body    Description. The value can contain 0 to 512 characters excluding angle brackets (< and >).
```

## Examples

```bash
hcloud ManageOneSCHCS CreateEp --cli-profile=profileName --name=value --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "enterprise_project": {
    "created_at": "2016-03-28T00:00:00Z",
    "delete_flag": true,
    "description": "xxx",
    "domain_id": "domainId",
    "domain_name": null,
    "id": "5aa119a8-d25b-45a7-8d1b-88e127885635",
    "name": "enterprise_project1",
    "project_id": "projectId",
    "project_name": null,
    "status": 1,
    "type": "prod",
    "updated_at": "2016-03-28T00:00:00Z",
    "vdc_id": "vdcId",
    "vdc_name": null
  }
}
```

## Common Error Codes

No built-in error code data for this service.
