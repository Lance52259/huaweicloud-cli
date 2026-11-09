# CreateListener

This API is used to add a listener.

- Service: GA (GA)
- API Version: v1
- Request: `POST /v1/listeners`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --listener.accelerator_id
    required    string    body    Specifies the ID of the global accelerator associated with the listener.
  --listener.name
    required    string    body    Specifies the listener name. The name can contain 1 to 64 characters. Only letters, digits, and hyphens (-) are allowed.
  --listener.port_ranges.[N].from_port
    required    integer    body    Specifies the start port number.
  --listener.port_ranges.[N].to_port
    required    integer    body    Specifies the end port number.
  --listener.protocol
    required    string    body    The protocol used by listeners to forward requests.
    Value range: **TCP** and **UDP**
  --listener.client_affinity
    optional    string    body    Specifies the client affinity. The value can be one of the following:
    - **Source IP address**: Requests from the same IP address are forwarded to the same endpoint.
    - **NONE**: Requests are evenly forwarded across the endpoints.
  --listener.description
    optional    string    body    Specifies the information about the listener. The value can contain 0 to 255 characters. The following characters are not allowed: <>
  --listener.tags.[N].key
    optional    string    body    The tag key.
    - A key can contain 1 to 128 characters. It cannot be left blank.
    - A key can contain UTF-8 letters, digits, spaces, and the following characters _.:=+-@
    - Do not enter a tag key starting with **_sys_**. Tag keys starting with **_sys_** are system tags.
  --listener.tags.[N].value
    optional    string    body    The tag value.
    - A value can contain 0 to 255 characters.
    - A value can contain UTF-8 letters, digits, spaces, and the following characters _.:/=+-@
    - The tag value can be empty or null.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GA CreateListener --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GA CreateListener --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "listener": {
      "accelerator_id": "ac1bf54f-6a23-4074-af77-800648d25bc8",
      "client_affinity": "SOURCE_IP",
      "description": "Listener description",
      "name": "Listener1",
      "port_ranges": [
        {
          "from_port": 4000,
          "to_port": 4200
        }
      ],
      "protocol": "TCP",
      "tags": [
        {
          "key": "key1",
          "value": "value1"
        }
      ]
    }
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GA CreateListener --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  listener.id
    string    Specifies the listener ID.
  listener.name
    string    Specifies the listener name. The name can contain 1 to 64 characters. Only letters, digits, and hyphens (-) are allowed.
  listener.description
    string    Specifies the information about the listener. The value can contain 0 to 255 characters. The following characters are not allowed: <>
  listener.protocol
    string    The protocol used by listeners to forward requests.
    Value range: **TCP** and **UDP**
  listener.status
    string    Specifies the provisioning status. The value can be one of the following:
    - **ACTIVE**: The resource is running.
    - **PENDING**: The status is to be determined.
    - **ERROR**: Failed to create the resource.
    - **DELETING**: The resource is being deleted.
  listener.port_ranges.[N].from_port
    integer    Specifies the start port number.
  listener.port_ranges.[N].to_port
    integer    Specifies the end port number.
  listener.client_affinity
    string    Specifies the client affinity. The value can be one of the following:
    - **Source IP address**: Requests from the same IP address are forwarded to the same endpoint.
    - **NONE**: Requests are evenly forwarded across the endpoints.
  listener.accelerator_id
    string    Specifies the ID of the global accelerator associated with the listener.
  listener.created_at
    string    Specifies when the listener was added.
  listener.updated_at
    string    Specifies when the listener was updated.
  listener.domain_id
    string    Specifies the tenant ID.
  listener.frozen_info.status
    integer    Specifies the status of a cloud service or resource. The value can be one of the following:
    - **0**: unfrozen/normal (The cloud service will recover after being unfrozen.)
    - **1**: frozen (Resources and data will be retained, but the cloud service cannot be used.)
    - **2**: deleted/terminated (Both resources and data will be cleared.)
  listener.frozen_info.effect
    integer    Specifies the status of the resource after being frozen. The value can be one of the following:
    - **1** (default): The resource is frozen and can be released.
    - **2**: The resource is frozen and cannot be released.
    - **3**: The resource is frozen and cannot be renewed.
  listener.frozen_info.scene.[N]
    array<string>    Specifies the service scenarios. The value can be one of the following:
    - **ARREAR**: The cloud service is in arrears, including expiration of yearly/monthly resources and fee deduction failure of pay-per-use resources.
    - **POLICE**: The cloud service is frozen for public security.
    - **ILLEGAL**: The cloud service is frozen due to violation of laws and regulations.
    - **VERIFY**: The cloud service is frozen because the user fails to pass the real-name authentication.
    - **PARTNER**: A partner freezes their customer's resources.
  listener.tags.[N].key
    string    The tag key.
    - A key can contain 1 to 128 characters. It cannot be left blank.
    - A key can contain UTF-8 letters, digits, spaces, and the following characters _.:=+-@
    - Do not enter a tag key starting with **_sys_**. Tag keys starting with **_sys_** are system tags.
  listener.tags.[N].value
    string    The tag value.
    - A value can contain 0 to 255 characters.
    - A value can contain UTF-8 letters, digits, spaces, and the following characters _.:/=+-@
    - The tag value can be empty or null.
  request_id
    string    Specifies the request ID.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "listener": {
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
  },
  "request_id": "915a14a6-867b-4af7-83d1-70efceb146f9"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
