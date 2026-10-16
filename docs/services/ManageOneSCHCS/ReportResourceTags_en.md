# ReportResourceTags

Report associations between tags and resources.
```
curl -i -k -H "Content-Type: application/json" -H "Accept:application/json"  -H "x-auth-token:" -X POST "https://{endpoint}/rest/tag/v3.0/tags/resources"  -d '{"resourceTags": [{ "key": "XXX","value": "XXX","region_id": "XXX","project_id": "XXX","resource_id": "XXX","resource_name": "XXXX","resource_type": "XXX","operation_type": "add|delete|delete_resource","operate_time": "20220709021737"}]}'

```
|SLA Item|Definition|
|-----|-----|
|Request success rate| >= 99.9%|
|Availability|Tier1|
|Data consistency|They are finally consistent. Inconsistency duration is less than 1 minute.|
|Throughput|60 times/minute|
|Throughput|10 times/second|
|TP50 request latency|1500 ms|
|TP99.9 request latency|3000 ms|


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `POST /rest/tag/v3.0/tags/resources`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --resourceTags.[N].operate_time
    required    string    body    Indicates the operation time. The value can contain a maximum of 32 characters in the format of YYYYMMDDHH24MISS.
  --resourceTags.[N].operation_type
    required    string    body    Indicates the operation type. Value add indicates that the resource is to be bound to a tag. Value delete indicates that the resource is to be unbound from a tag. Value delete_resource indicates that the resource is to be deleted.
  --resourceTags.[N].region_id
    required    string    body    Indicates the ID of the region where the resource instance resides. The value can contain a maximum of 36 characters.
  --resourceTags.[N].resource_id
    required    string    body    Indicates the resource ID. The value can contain a maximum of 36 characters.
  --resourceTags.[N].resource_name
    required    string    body    Indicates the resource name. The default value is a hyphen (-). The value can contain a maximum of 256 characters.
  --resourceTags.[N].resource_type
    required    string    body    Indicates the resource type, that is, the cloud service ID. The value can contain a maximum of 32 characters.
  --resourceTags.[N].cloud_infra_id
    optional    string    body    Indicates the ID of the resource pool where the resource instance resides. The value can contain a maximum of 36 characters.
  --resourceTags.[N].key
    optional    string    body    Indicates the tag key, which can contain a maximum of 36 characters. Only letters, digits, underscores (_), and hyphens (-) are allowed. The value cannot start with two consecutive underscores (_).
  --resourceTags.[N].project_id
    optional    string    body    Indicates the ID of the project to which the resource instance belongs. The value can contain a maximum of 36 characters.
  --resourceTags.[N].value
    optional    string    body    Indicates the tag value, which can contain a maximum of 43 characters. Only letters, digits, underscores (_), periods (.), and hyphens (-) are allowed.
```

## Examples

1. Run `hcloud ManageOneSCHCS ReportResourceTags --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ReportResourceTags --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "resourceTags": [
      {
        "cloud_infra_id": "value",
        "key": "value",
        "operate_time": "value",
        "operation_type": "value",
        "project_id": "value",
        "region_id": "value",
        "resource_id": "value",
        "resource_name": "value",
        "resource_type": "value",
        "value": "value"
      }
    ]
  }
}
```

```bash
hcloud ManageOneSCHCS ReportResourceTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

No built-in error code data for this service.
