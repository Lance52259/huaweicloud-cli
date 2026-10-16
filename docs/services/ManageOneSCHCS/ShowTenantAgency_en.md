# ShowTenantAgency

Querying Details About Cloud Service Agencies Supported by a Tenant. 

call the sample for curl:
```
curl -v -H "Content-Type:application/json" -H "x-auth-token: ******" -X GET  "https://ip:port/rest/vdc/v3.0/tenant-agencies/agency-detail"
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
- Request: `GET /rest/vdc/v3.0/tenant-agencies/agency-detail`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --agency_id
    optional    string    query    Indicates the agency ID. If the query is based on the agency ID, this parameter is mandatory.
  --agency_name
    optional    string    query    Indicates the agency name. If the query is based on the agency name, this parameter is mandatory.
```

## Examples

```bash
hcloud ManageOneSCHCS ShowTenantAgency --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "agency_type": "saphana",
  "create_time": "2024-01-16 12:41:43.0",
  "description": "create Agency test cksMD",
  "display_name": "tenant_agency_imLXR",
  "domain_id": "adb4ece2db7b4eaab149693fc16db3f0",
  "duration": "FOREVER",
  "expire_time": null,
  "iam_id": "d619bd8b-3d0d-4fc1-8b0d-909928126690",
  "id": "f09be972ca1c4a9a9ee715e2b5e36916",
  "name": "xxx",
  "roles": "[\"readonly\"]",
  "trust_domain_id": "de5f1d27fe1d4b00b13018f2e698d8c9",
  "trust_domain_name": "xxx",
  "trust_service_name": "{\"en_US\":\"Elastic Cloud Server\",\"zh_CN\":\"Elastic Cloud Server\"}",
  "vdc_id": "79764567-17b9-4cf4-a225-6fdb6cfabc58"
}
```

## Common Error Codes

No built-in error code data for this service.
