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

Successful response (HTTP 200) fields:

```text
  accelerators.[N].id
    string    Specifies the global accelerator ID.
  accelerators.[N].name
    string    Specifies the global accelerator name. The name can contain 1 to 64 characters. Only letters, digits, and hyphens (-) are allowed.
  accelerators.[N].description
    string    Specifies the description about the global accelerator. The value can contain 0 to 255 characters. The following characters are not allowed: <>
  accelerators.[N].status
    string    Specifies the provisioning status. The value can be one of the following:
    - **ACTIVE**: The resource is running.
    - **PENDING**: The status is to be determined.
    - **ERROR**: Failed to create the resource.
    - **DELETING**: The resource is being deleted.
  accelerators.[N].ip_sets.[N].ip_type
    string    The IP address type.
    Value range: **IPV4** and **IPV6**
  accelerators.[N].ip_sets.[N].ip_address
    string    Specifies the IP address.
  accelerators.[N].ip_sets.[N].area
    string    Specifies the acceleration area. The value can be one of the following:
    - **OUTOFCM**: Outside the Chinese mainland
    - **CM**: Chinese mainland
  accelerators.[N].created_at
    string    Specifies when the global accelerator was created.
  accelerators.[N].updated_at
    string    Specifies when the global accelerator was updated.
  accelerators.[N].domain_id
    string    Specifies the tenant ID.
  accelerators.[N].enterprise_project_id
    string    Specifies the enterprise project ID of the tenant.
  accelerators.[N].flavor_id
    string    Specifies the specification ID.
  accelerators.[N].frozen_info.status
    integer    Specifies the status of a cloud service or resource. The value can be one of the following:
    - **0**: unfrozen/normal (The cloud service will recover after being unfrozen.)
    - **1**: frozen (Resources and data will be retained, but the cloud service cannot be used.)
    - **2**: deleted/terminated (Both resources and data will be cleared.)
  accelerators.[N].frozen_info.effect
    integer    Specifies the status of the resource after being frozen. The value can be one of the following:
    - **1** (default): The resource is frozen and can be released.
    - **2**: The resource is frozen and cannot be released.
    - **3**: The resource is frozen and cannot be renewed.
  accelerators.[N].frozen_info.scene.[N]
    array<string>    Specifies the service scenarios. The value can be one of the following:
    - **ARREAR**: The cloud service is in arrears, including expiration of yearly/monthly resources and fee deduction failure of pay-per-use resources.
    - **POLICE**: The cloud service is frozen for public security.
    - **ILLEGAL**: The cloud service is frozen due to violation of laws and regulations.
    - **VERIFY**: The cloud service is frozen because the user fails to pass the real-name authentication.
    - **PARTNER**: A partner freezes their customer's resources.
  accelerators.[N].tags.[N].key
    string    The tag key.
    - A key can contain 1 to 128 characters. It cannot be left blank.
    - A key can contain UTF-8 letters, digits, spaces, and the following characters _.:=+-@
    - Do not enter a tag key starting with **_sys_**. Tag keys starting with **_sys_** are system tags.
  accelerators.[N].tags.[N].value
    string    The tag value.
    - A value can contain 0 to 255 characters.
    - A value can contain UTF-8 letters, digits, spaces, and the following characters _.:/=+-@
    - The tag value can be empty or null.
  page_info.next_marker
    string    Specifies the marker of the next page. If this parameter is left empty, the resource is on the last page.
  page_info.current_count
    integer    Specifies the number of resources on the current list.
  request_id
    string    Specifies the request ID.
```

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
