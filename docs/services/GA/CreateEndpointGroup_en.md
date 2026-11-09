# CreateEndpointGroup

This API is used to add an endpoint group.

- Service: GA (GA)
- API Version: v1
- Request: `POST /v1/endpoint-groups`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --endpoint_group.listeners.[N].id
    required    string    body    Specifies the ID of the associated listener.
  --endpoint_group.name
    required    string    body    Specifies the endpoint group name. The name can contain 1 to 64 characters. Only letters, digits, and hyphens (-) are allowed.
  --endpoint_group.region_id
    required    string    body    Specifies the region where the endpoint group belongs.
  --endpoint_group.description
    optional    string    body    Specifies the information about the endpoint group. The value can contain 0 to 255 characters. The following characters are not allowed: <>
  --endpoint_group.traffic_dial_percentage
    optional    integer    body    Specifies the percentage of traffic distributed to the endpoint group.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GA CreateEndpointGroup --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GA CreateEndpointGroup --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "endpoint_group": {
      "description": "endpoint-group description",
      "listeners": [
        {
          "id": "1b421c2d-7e78-4a78-9ee4-c8ccba41f15b"
        }
      ],
      "name": "endpoint-group1",
      "region_id": "ap-southeast-1",
      "traffic_dial_percentage": 10
    }
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GA CreateEndpointGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  endpoint_group.id
    string    Specifies the endpoint group ID.
  endpoint_group.name
    string    Specifies the endpoint group name. The name can contain 1 to 64 characters. Only letters, digits, and hyphens (-) are allowed.
  endpoint_group.description
    string    Specifies the information about the endpoint group. The value can contain 0 to 255 characters. The following characters are not allowed: <>
  endpoint_group.status
    string    Specifies the provisioning status. The value can be one of the following:
    - **ACTIVE**: The resource is running.
    - **PENDING**: The status is to be determined.
    - **ERROR**: Failed to create the resource.
    - **DELETING**: The resource is being deleted.
  endpoint_group.traffic_dial_percentage
    integer    Specifies the percentage of traffic distributed to the endpoint group.
  endpoint_group.region_id
    string    Specifies the region where the endpoint group belongs.
  endpoint_group.listeners.[N].id
    string    Specifies the ID of the associated listener.
  endpoint_group.created_at
    string    Specifies when the endpoint group was added.
  endpoint_group.updated_at
    string    Specifies when the endpoint group was updated.
  endpoint_group.domain_id
    string    Specifies the tenant ID.
  endpoint_group.frozen_info.status
    integer    Specifies the status of a cloud service or resource. The value can be one of the following:
    - **0**: unfrozen/normal (The cloud service will recover after being unfrozen.)
    - **1**: frozen (Resources and data will be retained, but the cloud service cannot be used.)
    - **2**: deleted/terminated (Both resources and data will be cleared.)
  endpoint_group.frozen_info.effect
    integer    Specifies the status of the resource after being frozen. The value can be one of the following:
    - **1** (default): The resource is frozen and can be released.
    - **2**: The resource is frozen and cannot be released.
    - **3**: The resource is frozen and cannot be renewed.
  endpoint_group.frozen_info.scene.[N]
    array<string>    Specifies the service scenarios. The value can be one of the following:
    - **ARREAR**: The cloud service is in arrears, including expiration of yearly/monthly resources and fee deduction failure of pay-per-use resources.
    - **POLICE**: The cloud service is frozen for public security.
    - **ILLEGAL**: The cloud service is frozen due to violation of laws and regulations.
    - **VERIFY**: The cloud service is frozen because the user fails to pass the real-name authentication.
    - **PARTNER**: A partner freezes their customer's resources.
  request_id
    string    Specifies the request ID.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "endpoint_group": {
    "created_at": "2019-01-08T01:21:37.151Z",
    "description": "endpoint-group description",
    "domain_id": "99a3fff0d03c428eac3678da6a7d0f24",
    "frozen_info": {
      "effect": 1,
      "scene": [
        "ARREAR",
        "POLICE"
      ],
      "status": 2
    },
    "id": "3a9f50bb-f041-4eac-a117-82472d8a0007",
    "listeners": [
      {
        "id": "1b11747a-b139-492f-9692-2df0b1c87193"
      }
    ],
    "name": "endpoint-group-name",
    "region_id": "ap-southeast-1",
    "status": "ACTIVE",
    "traffic_dial_percentage": 10,
    "updated_at": "2019-01-08T01:21:37.151Z"
  },
  "request_id": "915a14a6-867b-4af7-83d1-70efceb146f9"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
