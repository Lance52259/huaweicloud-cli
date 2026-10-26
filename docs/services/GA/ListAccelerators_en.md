# ListAccelerators

This API is used to query the global accelerators.

- Service: GA (GA)
- API Version: v1
- Request: `GET /v1/accelerators`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --enterprise_project_id
    optional    string    query    Specifies the enterprise project ID of the tenant.
  --id
    optional    string    query    Specifies the resource ID.
  --limit
    optional    integer    query    Specifies the number of resources on each page. If this parameter is not specified, the default value is **500**.
  --marker
    optional    string    query    Specifies the ID of the resource from which pagination query starts, that is, the ID of the last resource on the previous page. If the parameter is not specified, only resources on the first page are queried.
    This parameter must be used together with **limit**.
  --name
    optional    string    query    Specifies the resource name. The name can contain 0 to 64 characters. Only letters, digits, and hyphens (-) are allowed.
  --page_reverse
    optional    boolean    query    Specifies the page direction. The value can be **true** or **false**, and the default value is **false**. The last page in the list requested with **page_reverse** set to **false** will not contain the "next" link, and the last page in the list requested with **page_reverse** set to **true** will not contain the "previous" link.
  --status
    optional    string    query    Specifies the resource status. The value can be one of the following:
    - **ACTIVE**: The resource is running.
    - **PENDING**: The status is to be determined.
    - **ERROR**: Failed to create the resource.
    - **DELETING**: The resource is being deleted.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GA ListAccelerators --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GA ListAccelerators --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "enterprise_project_id": "value",
    "id": "value",
    "limit": 1,
    "marker": "value",
    "name": "value",
    "page_reverse": true,
    "status": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GA ListAccelerators --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "accelerators": [
    {
      "created_at": "2019-01-08T01:21:37.151Z",
      "description": "accelerator description",
      "domain_id": "99a3fff0d03c428eac3678da6a7d0f24",
      "enterprise_project_id": "0aad99bc-f5f6-4f78-8404-c598d76b0ed2",
      "flavor_id": "00000000-0000-0000-0000-000000000000",
      "frozen_info": {
        "effect": 1,
        "scene": [
          "ARREAR",
          "POLICE"
        ],
        "status": 2
      },
      "id": "ac1bf54f-6a23-4074-af77-800648d25bc8",
      "ip_sets": [
        {
          "area": "OUTOFCM",
          "ip_address": "208.188.100.1",
          "ip_type": "IPV4"
        }
      ],
      "name": "acceleratorName",
      "status": "ACTIVE",
      "tags": [
        {
          "key": "tagKey",
          "value": "tagValue"
        }
      ],
      "updated_at": "2019-01-08T01:21:37.151Z"
    }
  ],
  "page_info": {
    "current_count": 1,
    "next_marker": "ac1bf54f-6a23-4074-af77-800648d25bc8"
  },
  "request_id": "915a14a6-867b-4af7-83d1-70efceb146f9"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
