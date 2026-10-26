# ListProjectSubnets

This API is used to query the subnet information of a resource space in the HUAWEI CLOUD Stack scenario.

call the sample for curl:
```
curl -i -H "Accept: application/json" -H "x-auth-token: ******" -X GET "https://ip:port/rest/vdc/v3.0/projects/123/subnets"
```

|SLA Item|Definition|
|Request success rate| >= 99.9%|
|Availability|Tier1|
|Data consistency|They are finally consistent. Inconsistency duration is less than 1 minute.|
|Throughput|180 times/minute|
|Throughput|20 times/second|
|TP50 request latency|1500 ms|
|TP99.9 request latency|3000 ms|


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/vdc/v3.0/projects/{{project_id}}/subnets`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cloud_infra_id
    optional    string    query    cloud infra ID.
  --limit
    optional    integer    query    Maximum number of items displayed on each page. The value ranges from 1 to 100.
  --start
    optional    integer    query    Start page of the pagination query. The value ranges from 0 to 2147483647. The default value is 0.
  --version
    optional    string    query    Address type, Only IPv4 or IPv6 subnets can be queried.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS ListProjectSubnets --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ListProjectSubnets --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "cloud_infra_id": "value",
    "limit": 1,
    "start": 1,
    "version": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS ListProjectSubnets --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "subnets": [
    {
      "cloud_infra_id": "FUSION_CLOUD_cn-region-1",
      "create_at": 1561014801631,
      "id": "648d4c17-002c-406c-a5f6-750fcfa9f509",
      "ip": "0.0.0.0",
      "mask": "xxx.0.0.0",
      "name": "nenennene",
      "project_id": "f5eea513747542d6856e1483ff6ac880",
      "subnet_pool_id": "47115a05-edf0-4e41-a0c7-7501665c2537",
      "subnet_pool_name": "default",
      "version": "ipv4"
    }
  ],
  "total": 1
}
```

## Common Error Codes

No built-in error code data for this service.
