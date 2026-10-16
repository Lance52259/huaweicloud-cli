# ShowProjectDetails

This API is used to query details about a resource space. If the resource space is associated with multiple regions, the region_id, region_name, and region_status fields has no values. In this case, replace the interface address with /rest/vdc/v3.1/projects/{project_id}.

call the sample for curl:
```
curl -i -H "Accept: application/json" -H "x-auth-token: ******" -X GET "https://ip:port/rest/vdc/v3.0/projects/113f4394-2f54-472f-b03f-aacbd98f9cb4"
```

|SLA Item|Definition|
|Request success rate| >= 99.9%|
|Availability|Tier1|
|Data consistency|They are finally consistent. Inconsistency duration is less than 1 minute.|
|Throughput|300 times/minute|
|Throughput|60 times/second|
|TP50 request latency|1500 ms|
|TP99.9 request latency|3000 ms|


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/vdc/v3.0/projects/{{project_id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --service_id
    optional    string    query    Service ID that contains 1 to 255 characters.
```

## Examples

```bash
hcloud ManageOneSCHCS ShowProjectDetails --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "project": {
    "azs": [
      {
        "az_id": "4616189618054758402",
        "az_name": "80FCAZ",
        "az_status": "normal",
        "cloud_infra_id": "VRM_fm-test",
        "cloud_infra_name": "VRM_fm-test",
        "cloud_infra_status": "normal"
      },
      {
        "az_id": "4616189618054758401",
        "az_name": "90FCAZ",
        "az_status": "normal",
        "cloud_infra_id": "VRM_fm-test",
        "cloud_infra_name": "VRM_fm-test",
        "cloud_infra_status": "normal"
      }
    ],
    "description": "",
    "domain_id": "40f25e72939646838a1b62846d564b9b",
    "enabled": true,
    "id": "45c290a4407b4aa8b07a3dbcc6548288",
    "name": "project2",
    "region_id": "fm-test",
    "region_name": {
      "en_us": "fm-test",
      "zh_cn": "fm-162_166_7_193"
    },
    "region_status": "normal",
    "support_services": [],
    "tenant_id": "d97e5e2b-be4e-4328-ae9a-28e06c2c1b0f",
    "tenant_name": "gwvdc0903",
    "type": "vdc"
  }
}
```

## Common Error Codes

No built-in error code data for this service.
