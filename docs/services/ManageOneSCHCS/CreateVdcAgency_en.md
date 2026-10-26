# CreateVdcAgency

Creating a Cloud Service Agency in a Tenant.

call the sample for curl:
```
curl -v -H "Content-Type:application/json" -H "x-auth-token: ******" -X POST -d "{json}" "https://ip:port/rest/vdc/v3.0/vdc-agencies"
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
- Request: `POST /rest/vdc/v3.0/vdc-agencies`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --agency.domain_id
    required    string    body    Indicates the agency description.
  --agency.duration
    required    string    body    Indicates the validity period of the entrusting relationship. The value can be FOREVER or ONEDAY. The default value is FOREVER.
  --agency.name
    required    string    body    Indicates the agency name. Only letters (case-insensitive), digits, spaces or special characters -_,. are allowed. The value of this parameter can contain 1 to 64 characters.
  --agency.trust_domain_name
    required    string    body    Indicates the name of the delegated tenant.
  --agency.description
    optional    string    body    Indicates the agency description.
  --agency.display_name
    optional    string    body    Indicates the agency display name.
  --agency.region_id
    optional    string    body    Indicates the region ID.
  --agency.tag
    optional    string    body    SM scenario agency tag.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS CreateVdcAgency --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS CreateVdcAgency --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "agency": {
      "description": "value",
      "display_name": "value",
      "domain_id": "value",
      "duration": "value",
      "name": "value",
      "region_id": "value",
      "tag": "value",
      "trust_domain_name": "value"
    }
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS CreateVdcAgency --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 201)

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
