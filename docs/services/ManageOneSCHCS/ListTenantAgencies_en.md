# ListTenantAgencies

Querying Details About Cloud Service Agencies Supported by a Tenant. 

call the sample for curl:
```
curl -v -H "Content-Type:application/json" -H "x-auth-token: ******" -X GET  "https://ip:port/rest/vdc/v3.0/tenant-agencies?vdc_id=3081fc10-b065-4103-aeee-9e40d00fa008"
```

|SLA Item|Definition|
|Request success rate| >= 99.9%|
|Availability|Tier1|
|Data consistency|They are finally consistent. Inconsistency duration is less than 1 minute.|
|Throughput|120 times/minute|
|Throughput|20 times/second|
|TP50 request latency|1500 ms|
|TP99.9 request latency|3000 ms|


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/vdc/v3.0/tenant-agencies`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --vdc_id
    required    string    query    VDC id,A string of 1 to 36 characters that contain lowercase letters, digits, and hyphens (-).
  --agency_type
    optional    string    query    Indicates the agency type.
```

## Examples

```bash
hcloud ManageOneSCHCS ListTenantAgencies --cli-profile=profileName --vdc_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "agencies": [
    {
      "agency_type": null,
      "create_time": "2023-06-13 06:11:31.0",
      "description": "",
      "display_name": "",
      "domain_id": "domainId",
      "duration": "",
      "expire_time": null,
      "iam_id": null,
      "id": "22f9c5ae609c4c5dace2a1f7c8019431",
      "name": "agency-test",
      "roles": "[\"vdc_adm\"]",
      "trust_domain_id": "trustDomainId",
      "trust_domain_name": "trustDomainName",
      "trust_service_name": "{}",
      "vdc_id": "vdcId"
    }
  ]
}
```

## Common Error Codes

No built-in error code data for this service.
