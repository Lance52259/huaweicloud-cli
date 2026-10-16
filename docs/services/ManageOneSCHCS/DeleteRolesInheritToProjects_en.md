# DeleteRolesInheritToProjects

Remove the permissions granted using an agency from all services.

call the sample for curl:
```
curl -v -H "Content-Type:application/json" -H "x-auth-token: ******" -X DELETE "https://ip:port/rest/vdc/v3.0/vdc-agencies/06b38f8a54f7454d92c7768c627019ab/domains/xxx/roles/xxx/inherited_to_projects"
```

|SLA Item|Definition|
|Request success rate| >= 99.9%|
|Availability|Tier1|
|Data consistency|They are finally consistent. Inconsistency duration is less than 1 minute.|
|Throughput|90 times/minute|
|Throughput|10 times/second|
|TP50 request latency|1500 ms|
|TP99.9 request latency|3000 ms|


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `DELETE /rest/vdc/v3.0/vdc-agencies/{{agency_id}}/domains/{{domain_id}}/roles/{{role_id}}/inherited_to_projects`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --agency_id
    required    string    path    Indicates the agency ID.
  --domain_id
    required    string    path    Indicates the role ID.
  --role_id
    required    string    path    Indicates the role ID.
```

## Examples

```bash
hcloud ManageOneSCHCS DeleteRolesInheritToProjects --cli-profile=profileName --agency_id=value --domain_id=value --role_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

No built-in error code data for this service.
