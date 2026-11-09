# ListListeners

This API is used to query listeners.

- Service: GA (GA)
- API Version: v1
- Request: `GET /v1/listeners`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --accelerator_id
    optional    string    query    Specifies the global accelerator ID.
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

Run `hcloud GA ListListeners --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GA ListListeners --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "accelerator_id": "value",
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
hcloud GA ListListeners --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  listeners.[N].id
    string    Specifies the listener ID.
  listeners.[N].name
    string    Specifies the listener name. The name can contain 1 to 64 characters. Only letters, digits, and hyphens (-) are allowed.
  listeners.[N].description
    string    Specifies the information about the listener. The value can contain 0 to 255 characters. The following characters are not allowed: <>
  listeners.[N].protocol
    string    The protocol used by listeners to forward requests.
    Value range: **TCP** and **UDP**
  listeners.[N].status
    string    Specifies the provisioning status. The value can be one of the following:
    - **ACTIVE**: The resource is running.
    - **PENDING**: The status is to be determined.
    - **ERROR**: Failed to create the resource.
    - **DELETING**: The resource is being deleted.
  listeners.[N].port_ranges.[N].from_port
    integer    Specifies the start port number.
  listeners.[N].port_ranges.[N].to_port
    integer    Specifies the end port number.
  listeners.[N].client_affinity
    string    Specifies the client affinity. The value can be one of the following:
    - **Source IP address**: Requests from the same IP address are forwarded to the same endpoint.
    - **NONE**: Requests are evenly forwarded across the endpoints.
  listeners.[N].accelerator_id
    string    Specifies the ID of the global accelerator associated with the listener.
  listeners.[N].created_at
    string    Specifies when the listener was added.
  listeners.[N].updated_at
    string    Specifies when the listener was updated.
  listeners.[N].domain_id
    string    Specifies the tenant ID.
  listeners.[N].frozen_info.status
    integer    Specifies the status of a cloud service or resource. The value can be one of the following:
    - **0**: unfrozen/normal (The cloud service will recover after being unfrozen.)
    - **1**: frozen (Resources and data will be retained, but the cloud service cannot be used.)
    - **2**: deleted/terminated (Both resources and data will be cleared.)
  listeners.[N].frozen_info.effect
    integer    Specifies the status of the resource after being frozen. The value can be one of the following:
    - **1** (default): The resource is frozen and can be released.
    - **2**: The resource is frozen and cannot be released.
    - **3**: The resource is frozen and cannot be renewed.
  listeners.[N].frozen_info.scene.[N]
    array<string>    Specifies the service scenarios. The value can be one of the following:
    - **ARREAR**: The cloud service is in arrears, including expiration of yearly/monthly resources and fee deduction failure of pay-per-use resources.
    - **POLICE**: The cloud service is frozen for public security.
    - **ILLEGAL**: The cloud service is frozen due to violation of laws and regulations.
    - **VERIFY**: The cloud service is frozen because the user fails to pass the real-name authentication.
    - **PARTNER**: A partner freezes their customer's resources.
  listeners.[N].tags.[N].key
    string    The tag key.
    - A key can contain 1 to 128 characters. It cannot be left blank.
    - A key can contain UTF-8 letters, digits, spaces, and the following characters _.:=+-@
    - Do not enter a tag key starting with **_sys_**. Tag keys starting with **_sys_** are system tags.
  listeners.[N].tags.[N].value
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
  "listeners": [
    {
      "accelerator_id": "ac1bf54f-6a23-4074-af77-800648d25bc8",
      "client_affinity": "SOURCE_IP",
      "created_at": "2019-01-08T01:21:37.151Z",
      "description": "listener description",
      "domain_id": "99a3fff0d03c428eac3678da6a7d0f24",
      "frozen_info": {
        "effect": 1,
        "scene": [
          "ARREAR",
          "POLICE"
        ],
        "status": 2
      },
      "id": "1b11747a-b139-492f-9692-2df0b1c87193",
      "name": "listenerName",
      "port_ranges": [
        {
          "from_port": 4000,
          "to_port": 4200
        }
      ],
      "protocol": "TCP",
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
    "next_marker": "1b11747a-b139-492f-9692-2df0b1c87193"
  },
  "request_id": "915a14a6-867b-4af7-83d1-70efceb146f9"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
