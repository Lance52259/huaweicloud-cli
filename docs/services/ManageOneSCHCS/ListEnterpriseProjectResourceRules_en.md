# ListEnterpriseProjectResourceRules

Query resource rules by quota unit ID.

call the sample for curl:
```
curl -i -H "Accept: application/json" -H "x-auth-token: ******" -X GET "https://ip:port/rest/vdc/v3.2/enterprise-projects/{enterprise_project_id}/resource-rules"
```

|SLA Item|Definition|
|Request success rate| >= 99.9%|
|Availability|Tier1|
|Data consistency|They are finally consistent. Inconsistency duration is less than 1 minute.|
|Throughput|270 times/minute|
|Throughput|20 times/second|
|TP50 request latency|1500 ms|
|TP99.9 request latency|3000 ms|


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/vdc/v3.2/enterprise-projects/{{enterprise_project_id}}/resource-rules`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --enterprise_project_id
    required    string    path    Quota unit ID. The value can contain 1 to 36 characters. Only lowercase letters, digits, and hyphens (-) are allowed.
  --is_contain_eps
    optional    boolean    query    whether resource rules contain eps or not.
```

## Examples

```bash
hcloud ManageOneSCHCS ListEnterpriseProjectResourceRules --cli-profile=profileName --enterprise_project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "resource_rules": {
    "description": "description",
    "domain_id": "domain_id",
    "id": "id",
    "name": "name",
    "regions": [
      ""
    ],
    "type": "project",
    "vdc_id": "vdc_id",
    "vdc_name": "vdc_name"
  }
}
```

## Common Error Codes

No built-in error code data for this service.
