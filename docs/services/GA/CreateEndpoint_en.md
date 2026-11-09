# CreateEndpoint

This API is used to add an endpoint.

- Service: GA (GA)
- API Version: v1
- Request: `POST /v1/endpoint-groups/{{endpoint_group_id}}/endpoints`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --endpoint_group_id
    required    string    path    Specifies the endpoint group ID.
  --endpoint.ip_address
    required    string    body    Specifies the IP address of the endpoint.
  --endpoint.resource_id
    required    string    body    Specifies the endpoint ID, for example, EIP ID.
  --endpoint.resource_type
    required    string    body    The endpoint type. Value range:
    - **EIP**: EIPs in your account
    - **ECS**: ECSs on a private network in your account
    - **ELB**: Load balancers on a private network in your account
    - **CUSTOM_IP**: Public IP addresses outside the cloud
    - **CUSTOM_DOMAIN_NAME**: Public domain names outside the cloud
    - **CUSTOM_EIP**: EIPs in the current region
  --endpoint.weight
    optional    integer    body    Specifies the weight of the endpoint based on which the listener distributes traffic.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GA CreateEndpoint --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GA CreateEndpoint --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "endpoint": {
      "ip_address": "208.182.11.121",
      "resource_id": "1923923e-fe8a-484f-bdbc-e11559b1f48f",
      "resource_type": "EIP",
      "weight": 10
    }
  },
  "path": {
    "endpoint_group_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GA CreateEndpoint --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  endpoint.id
    string    Specifies the endpoint ID.
  endpoint.resource_id
    string    Specifies the endpoint ID.
  endpoint.endpoint_group_id
    string    Specifies the endpoint group ID.
  endpoint.resource_type
    string    -
  endpoint.resource_type
    string    The endpoint type. Value range:
    - **EIP**: EIPs in your account
    - **ECS**: ECSs on a private network in your account
    - **ELB**: Load balancers on a private network in your account
    - **CUSTOM_IP**: Public IP addresses outside the cloud
    - **CUSTOM_DOMAIN_NAME**: Public domain names outside the cloud
    - **CUSTOM_EIP**: EIPs in the current region
  endpoint.status
    string    Specifies the provisioning status. The value can be one of the following:
    - **ACTIVE**: The resource is running.
    - **PENDING**: The status is to be determined.
    - **ERROR**: Failed to create the resource.
    - **DELETING**: The resource is being deleted.
  endpoint.weight
    integer    Specifies the weight of the endpoint based on which the listener distributes traffic.
  endpoint.health_state
    string    Specifies the health check result of the endpoint. The value can be one of the following:
    - **INITIAL**: Initial
    - **HEALTHY**: Healthy
    - **UNHEALTHY**: Unhealthy
    - **NO_MONITOR**: Not monitored
  endpoint.created_at
    string    Specifies when the endpoint was added.
  endpoint.updated_at
    string    Specifies when the endpoint was updated.
  endpoint.domain_id
    string    Specifies the tenant ID.
  endpoint.ip_address
    string    Specifies the IP address of the endpoint.
  endpoint.frozen_info.status
    integer    Specifies the status of a cloud service or resource. The value can be one of the following:
    - **0**: unfrozen/normal (The cloud service will recover after being unfrozen.)
    - **1**: frozen (Resources and data will be retained, but the cloud service cannot be used.)
    - **2**: deleted/terminated (Both resources and data will be cleared.)
  endpoint.frozen_info.effect
    integer    Specifies the status of the resource after being frozen. The value can be one of the following:
    - **1** (default): The resource is frozen and can be released.
    - **2**: The resource is frozen and cannot be released.
    - **3**: The resource is frozen and cannot be renewed.
  endpoint.frozen_info.scene.[N]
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
  "endpoint": {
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
  },
  "request_id": "915a14a6-867b-4af7-83d1-70efceb146f9"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
