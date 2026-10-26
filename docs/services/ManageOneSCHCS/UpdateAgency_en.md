# UpdateAgency

Modify an agency.

call the sample for curl:
```
curl -v -H "Content-Type:application/json" -H "x-auth-token: ******" -X PUT -d "{json}" "https://ip:port/rest/vdc/v3.0/vdc-agencies/06b38f8a54f7454d92c7768c627019ab"
```

|SLA Item|Definition|
|Request success rate| >= 99.9%|
|Availability|Tier1|
|Data consistency|They are finally consistent. Inconsistency duration is less than 1 minute.|
|Throughput|60 times/minute|
|Throughput|10 times/second|
|TP50 request latency|1500 ms|
|TP99.9 request latency|3000 ms|


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `PUT /rest/vdc/v3.0/vdc-agencies/{{agency_id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --agency_id
    required    string    path    Indicates the agency ID.
  --agency.description
    optional    string    body    Agency description. It can contain 0 to 255 characters and cannot include greater-than signs (>) or less-than signs (<).
  --agency.display_name
    optional    string    body    Indicates the agency display name.
  --agency.trust_domain_id
    optional    string    body    ID of the tenant that the agency will be used for. Either trust_domain_name or trust_domain_id must be specified. If both are specified, trust_domain_name verification takes precedence.
  --agency.trust_domain_name
    optional    string    body    Name of the tenant that the agency will be used for. Either trust_domain_name or trust_domain_id must be specified. If both are specified, trust_domain_name verification takes precedence.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS UpdateAgency --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS UpdateAgency --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "agency": {
      "description": "value",
      "display_name": "value",
      "trust_domain_id": "value",
      "trust_domain_name": "value"
    }
  },
  "path": {
    "agency_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS UpdateAgency --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "agency": {
    "create_time": "2023-03-07 01:39:08.0",
    "description": "",
    "domain_id": "ffc8ff410bed405db4574a237213247e",
    "duration": "FOREVER",
    "expire_time": null,
    "id": "40fe40c1e4d44e42820a83079a984d7f",
    "name": "agency-test",
    "trust_domain_id": "f064516f12964af4925a67852e104b76",
    "trust_domain_name": "xxx"
  }
}
```

## Common Error Codes

No built-in error code data for this service.
