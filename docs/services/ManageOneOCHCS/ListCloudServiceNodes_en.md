# ListCloudServiceNodes

Query Associations Between Cloud Service Nodes and Monitoring Templates.

- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `GET /rest/mosmservice/v1/services/{{serviceId}}/node-monitors`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --serviceId
    required    string    path    Indicates the service ID, which can be obtained by calling the Querying Cloud Services API.
```

## Examples

```bash
hcloud ManageOneOCHCS ListCloudServiceNodes --cli-profile=profileName --serviceId=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "node-monitors": [
    {
      "hostIp": "192.168.26.62",
      "logConfig": "mo_logconfig",
      "macros": [
        {
          "macro": "HOST_IP",
          "value": "192.168.26.62"
        }
      ],
      "monitorTemplateId": "cloud_sop_redis_template"
    },
    {
      "hostIp": "192.168.26.64",
      "logConfig": "mo_logconfig",
      "monitorTemplateId": "cloud_sop_service_template"
    }
  ]
}
```

## Common Error Codes

No built-in error code data for this service.
