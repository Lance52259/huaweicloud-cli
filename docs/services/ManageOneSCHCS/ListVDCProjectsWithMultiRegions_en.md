# ListVDCProjectsWithMultiRegions

This API is used to query resource spaces in a specified VDC.

call the sample for curl:
```
curl -i -H "Accept: application/json" -H "x-auth-token: ******" -X GET "https://ip:port/rest/vdc/v3.1/vdcs/113f4394-2f54-472f-b03f-aacbd98f9cb4/projects"
```

|SLA Item|Definition|
|Request success rate| >= 99.9%|
|Availability|Tier1|
|Data consistency|They are finally consistent. Inconsistency duration is less than 1 minute.|
|Throughput|600 times/minute|
|Throughput|50 times/second|
|TP50 request latency|1500 ms|
|TP99.9 request latency|3000 ms|


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/vdc/v3.1/vdcs/{{vdc_id}}/projects`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --vdc_id
    required    string    path    VDC ID,A string of 1 to 36 characters that contain lowercase letters, digits, and hyphens (-).
  --inherit
    optional    boolean    query    Indicates whether to query all resource spaces associated with the VDC and its lower-level VDCs.
  --is_shared
    optional    string    query    Indicates whether the VPC can be shared. Value true indicates that it can be shared. Value false indicates that it cannot be shared. If Support Shared VPC is set to Yes, users with resource space authorization can use the VPC and subnets created by the administrator in the resource space. Users in different VDCs can access the same VPC to share network resources, which facilitates management and monitoring.
  --limit
    optional    string    query    Maximum number of items displayed on each page. The value ranges from 0 to 1000.
  --name
    optional    string    query    Indicates the name used for a fuzzy search. The value can contain 1 to 64 characters.
  --sort_dir
    optional    string    query    Sort direction, value range asc, desc.
  --sort_key
    optional    string    query    Sorting field. The value can only be name.
  --start
    optional    string    query    Start page of the pagination query. The value ranges from 0 to 2147483647. The default value is 0.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS ListVDCProjectsWithMultiRegions --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ListVDCProjectsWithMultiRegions --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "vdc_id": "value"
  },
  "query": {
    "inherit": true,
    "is_shared": "value",
    "limit": "value",
    "name": "value",
    "sort_dir": "value",
    "sort_key": "value",
    "start": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS ListVDCProjectsWithMultiRegions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "projects": [
    {
      "create_user_id": "fe5c3cde7ac14b99875b5182dfbe4b0a",
      "create_user_name": "mo_bss_admin",
      "description": "",
      "display_name": "cn-global-137_803",
      "domain_id": "c7e1d0f7eba14b8bbe67e7dec470eb90",
      "enabled": true,
      "id": "8c91293f24104f17bf7413bf5ec86c74",
      "is_shared": false,
      "name": "cn-global-137_803",
      "regions": [
        {
          "region_id": "cn-global-137",
          "region_name": {
            "en_us": "xxxxx",
            "zh_cn": "xxxxx"
          },
          "region_status": "normal",
          "region_type": null
        }
      ],
      "tenant_id": "ee8f234a-a8b2-4e58-baa1-6d5426d24b97",
      "tenant_name": "xxxx"
    },
    {
      "create_user_id": "fe5c3cde7ac14b99875b5182dfbe4b0a",
      "create_user_name": "mo_bss_admin",
      "description": "",
      "display_name": "cn-global-137_nh_p1",
      "domain_id": "c7e1d0f7eba14b8bbe67e7dec470eb90",
      "enabled": true,
      "id": "25fade05f4f14b7abb3d701807a98cd5",
      "is_shared": false,
      "name": "cn-global-137_nh_p1",
      "regions": [
        {
          "region_id": "cn-global-137",
          "region_name": {
            "en_us": "xxxxx",
            "zh_cn": "xxxxx"
          },
          "region_status": "normal",
          "region_type": null
        }
      ],
      "tenant_id": "ee8f234a-a8b2-4e58-baa1-6d5426d24b97",
      "tenant_name": "xxxx"
    }
  ],
  "total": 2
}
```

## Common Error Codes

No built-in error code data for this service.
