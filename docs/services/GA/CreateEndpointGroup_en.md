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
      "description": "value",
      "listeners": [
        {
          "id": "value"
        }
      ],
      "name": "value",
      "region_id": "value",
      "traffic_dial_percentage": 1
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
