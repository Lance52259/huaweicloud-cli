# ListEndpoints

This API is used to query endpoints in an endpoint group.

- Service: GA (GA)
- API Version: v1
- Request: `GET /v1/endpoint-groups/{{endpoint_group_id}}/endpoints`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --endpoint_group_id
    required    string    path    Specifies the endpoint group ID.
  --id
    optional    string    query    Specifies the resource ID.
  --limit
    optional    integer    query    Specifies the number of resources on each page. If this parameter is not specified, the default value is **500**.
  --marker
    optional    string    query    Specifies the ID of the resource from which pagination query starts, that is, the ID of the last resource on the previous page. If the parameter is not specified, only resources on the first page are queried.
    This parameter must be used together with **limit**.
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

Run `hcloud GA ListEndpoints --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GA ListEndpoints --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "endpoint_group_id": "value"
  },
  "query": {
    "id": "value",
    "limit": 1,
    "marker": "value",
    "page_reverse": true,
    "status": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GA ListEndpoints --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  endpoints.[N].id
    string    Specifies the endpoint ID.
  endpoints.[N].resource_id
    string    Specifies the endpoint ID.
  endpoints.[N].endpoint_group_id
    string    Specifies the endpoint group ID.
  endpoints.[N].resource_type
    string    -
  endpoints.[N].resource_type
    string    The endpoint type. Value range:
    - **EIP**: EIPs in your account
    - **ECS**: ECSs on a private network in your account
    - **ELB**: Load balancers on a private network in your account
    - **CUSTOM_IP**: Public IP addresses outside the cloud
    - **CUSTOM_DOMAIN_NAME**: Public domain names outside the cloud
    - **CUSTOM_EIP**: EIPs in the current region
  endpoints.[N].status
    string    Specifies the provisioning status. The value can be one of the following:
    - **ACTIVE**: The resource is running.
    - **PENDING**: The status is to be determined.
    - **ERROR**: Failed to create the resource.
    - **DELETING**: The resource is being deleted.
  endpoints.[N].weight
    integer    Specifies the weight of the endpoint based on which the listener distributes traffic.
  endpoints.[N].health_state
    string    Specifies the health check result of the endpoint. The value can be one of the following:
    - **INITIAL**: Initial
    - **HEALTHY**: Healthy
    - **UNHEALTHY**: Unhealthy
    - **NO_MONITOR**: Not monitored
  endpoints.[N].created_at
    string    Specifies when the endpoint was added.
  endpoints.[N].updated_at
    string    Specifies when the endpoint was updated.
  endpoints.[N].domain_id
    string    Specifies the tenant ID.
  endpoints.[N].ip_address
    string    Specifies the IP address of the endpoint.
  endpoints.[N].frozen_info.status
    integer    Specifies the status of a cloud service or resource. The value can be one of the following:
    - **0**: unfrozen/normal (The cloud service will recover after being unfrozen.)
    - **1**: frozen (Resources and data will be retained, but the cloud service cannot be used.)
    - **2**: deleted/terminated (Both resources and data will be cleared.)
  endpoints.[N].frozen_info.effect
    integer    Specifies the status of the resource after being frozen. The value can be one of the following:
    - **1** (default): The resource is frozen and can be released.
    - **2**: The resource is frozen and cannot be released.
    - **3**: The resource is frozen and cannot be renewed.
  endpoints.[N].frozen_info.scene.[N]
    array<string>    Specifies the service scenarios. The value can be one of the following:
    - **ARREAR**: The cloud service is in arrears, including expiration of yearly/monthly resources and fee deduction failure of pay-per-use resources.
    - **POLICE**: The cloud service is frozen for public security.
    - **ILLEGAL**: The cloud service is frozen due to violation of laws and regulations.
    - **VERIFY**: The cloud service is frozen because the user fails to pass the real-name authentication.
    - **PARTNER**: A partner freezes their customer's resources.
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
  "endpoints": [
    {
      "created_at": "2019-01-08T01:21:37.151Z",
      "domain_id": "99a3fff0d03c428eac3678da6a7d0f24",
      "endpoint_group_id": "3a9f50bb-f041-4eac-a117-82472d8a0007",
      "frozen_info": {
        "effect": 1,
        "scene": [
          "ARREAR",
          "POLICE"
        ],
        "status": 2
      },
      "health_state": "HEALTHY",
      "id": "0aa23a52-1ac2-4a2d-8dfa-1e11cb26079d",
      "ip_address": "208.182.11.121",
      "resource_id": "08155cd2-5897-49be-933f-eec757fd4010",
      "resource_type": "EIP",
      "status": "ACTIVE",
      "updated_at": "2019-01-08T01:21:37.151Z",
      "weight": 10
    }
  ],
  "page_info": {
    "current_count": 1,
    "next_marker": "0aa23a52-1ac2-4a2d-8dfa-1e11cb26079d"
  },
  "request_id": "915a14a6-867b-4af7-83d1-70efceb146f9"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
