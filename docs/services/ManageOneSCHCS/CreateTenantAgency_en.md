# CreateTenantAgency

Creating a Cloud Service Agency in a Tenant.
To create an agency in a specified region, It can be replaced by POST /rest/vdc/v3.0/vdc-agencies.

call the sample for curl:
```
curl -v -H "Content-Type:application/json" -H "x-auth-token: ******" -X POST -d "{json}" "https://ip:port/rest/vdc/v3.0/tenant-agencies"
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
- Request: `POST /rest/vdc/v3.0/tenant-agencies`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --agency.agency_type
    required    string    body    Indicates the agency type.
  --agency.display_name
    required    string    body    Indicates the agency name.
  --agency.duration
    required    string    body    Indicates the validity period of the entrusting relationship. The value can be FOREVER or ONEDAY.
  --agency.roles.[N]
    required    array<string>    body    Indicates the permission list.
  --agency.trust_service_id
    required    string    body    Indicates the ID of the service to which the agency belongs.
  --agency.description
    optional    string    body    Indicates the agency description.
  --agency.vdc_id
    optional    string    body    Indicates the ID of the VDC to which the agency belongs.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS CreateTenantAgency --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS CreateTenantAgency --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "agency": {
      "agency_type": "value",
      "description": "value",
      "display_name": "value",
      "duration": "value",
      "roles": [
        {}
      ],
      "trust_service_id": "value",
      "vdc_id": "value"
    }
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS CreateTenantAgency --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 201)

```json
{
  "agency": {
    "agency_type": "saphana",
    "create_time": "2017-01-04 09:09:15",
    "description": " testsfdaas",
    "display_name": "saphana",
    "domain_id": "0ae9c6993a2e47bb8c4c7a9bb8278d61",
    "duration": null,
    "expire_time": null,
    "id": "afca8ddf2e92469a8fd26a635da5206f",
    "name": "exampleagency",
    "trust_domain_id": "b3f266d0c08544a0859740de8b84e850",
    "trust_domain_name": "op_svc_ecs",
    "vdc_id": "0f1e8fb3c52e46cc8cb3c5b38a58ffa8"
  }
}
```

## Common Error Codes

No built-in error code data for this service.
