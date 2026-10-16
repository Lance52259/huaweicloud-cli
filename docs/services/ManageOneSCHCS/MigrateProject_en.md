# MigrateProject

This API is used to migrate a resource space to a specified VDC.

call the sample for curl:
```
curl -v -H "Content-Type:application/json" -X PUT -d "{json}" "https://ip:port/rest/vdc/v3.1/projects/8c9a4a2190514601b3cae1f7de2fc568/migrate-vdc/166bfad2-ae8d-47e5-96b7-2fc7e43a4d39" 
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
- Request: `PUT /rest/vdc/v3.1/projects/{{project_id}}/migrate-vdc/{{vdc_id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --vdc_id
    required    string    path    VDC ID.
  --dst_quota_unit
    optional    string    body    Indicate target quota units.
  --migrate_to_default
    optional    boolean    body    Indicate whether quota units need to be migrated synchronously, used in the Cloud Federation scenario.
  --src_quota_unit
    optional    string    body    Indicate source quota units.
```

## Examples

1. Run `hcloud ManageOneSCHCS MigrateProject --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS MigrateProject --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "dst_quota_unit": "value",
    "migrate_to_default": true,
    "src_quota_unit": "value"
  },
  "path": {
    "project_id": "value",
    "vdc_id": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS MigrateProject --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

No built-in error code data for this service.
