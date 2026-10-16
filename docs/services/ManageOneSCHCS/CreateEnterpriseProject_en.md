# CreateEnterpriseProject

Create an quota unit.

call the sample for curl:
```
curl -v -H "Content-Type:application/json" -H "x-auth-token: ******" -X POST -d "{json}" "https://ip:port/rest/vdc/v3.2/enterprise-projects"
```

|SLA Item|Definition|
|Request success rate| >= 99.9%|
|Availability|Tier1|
|Data consistency|They are finally consistent. Inconsistency duration is less than 1 minute.|
|Throughput|150 times/minute|
|Throughput|10 times/second|
|TP50 request latency|1500 ms|
|TP99.9 request latency|3000 ms|


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `POST /rest/vdc/v3.2/enterprise-projects`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --enterprise_project.domain_id
    required    string    body    ID of a tenant to which the project belongs.
  --enterprise_project.end_time
    required    integer    body    End time of the quota unit validity period.
  --enterprise_project.name
    required    string    body    Quota unit name. The value consists of 1 to 64 characters and can contain only letters, digits, hyphens (-), underscores (_), dots (.), spaces, and brackets. It cannot start with a decimal point and a space, and cannot end with a space.
  --enterprise_project.start_time
    required    integer    body    Start time of the quota unit validity period.
  --enterprise_project.vdc_id
    required    string    body    ID of a department to which the project belongs.
  --enterprise_project.description
    optional    string    body    Description. The value can contain 0 to 255 characters excluding angle brackets (<>).
  --enterprise_project.owner_id
    optional    string    body    Owner ID. The value consists of 1 to 64 characters and can contain only lowercase letters, digits, and hyphens (-).
```

## Examples

1. Run `hcloud ManageOneSCHCS CreateEnterpriseProject --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS CreateEnterpriseProject --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "enterprise_project": {
      "description": "value",
      "domain_id": "value",
      "end_time": 1,
      "name": "value",
      "owner_id": "value",
      "start_time": 1,
      "vdc_id": "value"
    }
  }
}
```

```bash
hcloud ManageOneSCHCS CreateEnterpriseProject --cli-profile=profileName --cli-jsonInput=request.json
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
    "id": "11449da66aeb467b988c610667858f68"
  }
}
```

## Common Error Codes

No built-in error code data for this service.
