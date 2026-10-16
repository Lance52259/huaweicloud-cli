# DeleteEnterpriseProjectResourceRules

Delete a resource rule associated with an quota unit.

call the sample for curl:
```
curl -v -H "Content-Type:application/json" -H "x-auth-token: ******" -X DELETE -d "{json}" "https://ip:port/rest/vdc/v3.2/enterprise-projects/{enterprise_project_id}/resource-rules/{resource_rule_id}"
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
- Request: `DELETE /rest/vdc/v3.2/enterprise-projects/{{enterprise_project_id}}/resource-rules/{{resource_rule_id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --enterprise_project_id
    required    string    path    Quota unit ID. The value can contain 1 to 36 characters. Only lowercase letters, digits, and hyphens (-) are allowed.
  --resource_rule_id
    required    string    path    Resource rule ID. The value can contain 1 to 36 characters. Only lowercase letters, digits, and hyphens (-) are allowed.
```

## Examples

```bash
hcloud ManageOneSCHCS DeleteEnterpriseProjectResourceRules --cli-profile=profileName --enterprise_project_id=value --resource_rule_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

No built-in error code data for this service.
