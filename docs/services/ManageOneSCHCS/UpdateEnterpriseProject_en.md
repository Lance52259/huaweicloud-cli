# UpdateEnterpriseProject

Change an quota unit.

call the sample for curl:
```
curl -v -H "Content-Type:application/json" -H "x-auth-token: ******" -X PUT -d "{json}" "https://ip:port/rest/vdc/v3.2/enterprise-projects/113f4394-2f54-472f-b03f-aacbd98f9cb4"
```

|SLA Item|Definition|
|Request success rate| >= 99.9%|
|Availability|Tier1|
|Data consistency|They are finally consistent. Inconsistency duration is less than 1 minute.|
|Throughput|180 times/minute|
|Throughput|10 times/second|
|TP50 request latency|1500 ms|
|TP99.9 request latency|3000 ms|


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `PUT /rest/vdc/v3.2/enterprise-projects/{{enterprise_project_id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --enterprise_project_id
    required    string    path    Quota unit ID. The value can contain 1 to 36 characters. Only lowercase letters, digits, and hyphens (-) are allowed.
  --enterprise_project.domain_id
    required    string    body    ID of a tenant to which the project belongs, and this parameter does not support modification.
  --enterprise_project.end_time
    required    integer    body    End time of the quota unit validity period.
  --enterprise_project.name
    required    string    body    Quota unit name. The value consists of 1 to 64 characters and can contain only letters, digits, hyphens (-), underscores (_), dots (.), spaces, and brackets. It cannot start with a decimal point and a space, and cannot end with a space.
  --enterprise_project.start_time
    required    integer    body    Start time of the quota unit validity period.
  --enterprise_project.description
    optional    string    body    Description. The value can contain 0 to 255 characters excluding angle brackets (<>).
  --enterprise_project.owner_id
    optional    string    body    Owner ID. The value consists of 1 to 64 characters and can contain only lowercase letters, digits, and hyphens (-).
  --enterprise_project.type
    optional    string    body    Quota unit type.
```

## Examples

1. Run `hcloud ManageOneSCHCS UpdateEnterpriseProject --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS UpdateEnterpriseProject --skeleton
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
      "type": "value"
    }
  },
  "path": {
    "enterprise_project_id": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS UpdateEnterpriseProject --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

No built-in error code data for this service.
