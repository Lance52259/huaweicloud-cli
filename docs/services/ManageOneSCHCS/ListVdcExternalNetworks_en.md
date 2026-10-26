# ListVdcExternalNetworks

Querying the list of external networks of a tenant.

call the sample for curl:
```
curl -i -H "Accept: application/json" -H "x-auth-token: ******" -X GET "https://ip:port/rest/vdc/v3.0/vdcs/external-networks"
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
- Request: `GET /rest/vdc/v3.0/vdcs/{{vdc_id}}/external-networks`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --vdc_id
    required    string    path    Tenant ID, A string of 1 to 36 characters that contain lowercase letters, digits, and hyphens (-).
  --cloud_infra_id
    required    string    query    Indicates the resource pool ID, which can contain 1 to 64 characters.
  --limit
    optional    integer    query    Maximum number of items displayed on each page. The value ranges from 0 to 100.
  --name
    optional    string    query    Indicates the network name used for an exact search. The value can contain1 to 64 characters. Only letters, digits, hyphens (-), and underscores (_) are allowed.
  --start
    optional    integer    query    Start page of the pagination query. The value ranges from 0 to 2147483647. The default value is 0.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS ListVdcExternalNetworks --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ListVdcExternalNetworks --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "vdc_id": "value"
  },
  "query": {
    "cloud_infra_id": "value",
    "limit": 1,
    "name": "value",
    "start": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS ListVdcExternalNetworks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "external_networks": [
    {
      "description": "",
      "group": "group1",
      "id": "a4b8666e-540b-4030-8ca0-fab05f478f86",
      "location": null,
      "name": "dummy_external_network",
      "service_availability_zones": [
        "fsp137.type1"
      ],
      "service_types": [
        "Location"
      ]
    }
  ],
  "total": 1
}
```

## Common Error Codes

No built-in error code data for this service.
