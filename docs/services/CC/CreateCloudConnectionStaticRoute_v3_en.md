# CreateCloudConnectionStaticRoute

This API is used to create a static route for a cloud connection.

- Service: CC (CC)
- API Version: v3
- Request: `POST /v3/{{domain_id}}/ccaas/cloud-connection/{{cloud_connection_id}}/static-routes`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --cloud_connection_id
    required    string    path    Cloud connection ID.
  --domain_id
    required    string    path    Account ID.
  --static_route
    required    object    body    -
  --static_route.attachments.[N]
    required    object    body    The next hop attachments.
  --static_route.attachments.[N].attachment_id
    required    string    body    Attachment ID of the cloud connection.
  --static_route.attachments.[N].attachment_instance_type
    required    string    body    Type of resources that can be added to a cloud connection as attachments.
    - **vpc**: VPC
    - **vpn**: VPN
    - **dc_gateway**: DC gateway
  --static_route.attachments.[N].priority
    required    integer    body    Route priority. **0** indicates a standby route, and **1** indicates an active route. The default value is **1**.
  --static_route.destination
    required    string    body    Destination.
  --static_route.is_blackhole
    required    boolean    body    Whether the route is a blackhole route. The default value is **false**.
  --static_route.segment_id
    required    string    body    Cloud connection segment ID.
  --static_route.description
    optional    string    body    Resource description. Angle brackets (<>) are not allowed.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CC CreateCloudConnectionStaticRoute/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CC CreateCloudConnectionStaticRoute/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "static_route": {
      "attachments": [
        {
          "attachment_id": "value",
          "attachment_instance_type": "value",
          "priority": 1
        }
      ],
      "description": "value",
      "destination": "value",
      "is_blackhole": true,
      "segment_id": "value"
    }
  },
  "path": {
    "cloud_connection_id": "value",
    "domain_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CC CreateCloudConnectionStaticRoute/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 202)

```json
{
  "request_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
  "static_route": {
    "attachments": [
      {
        "attachment_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
        "attachment_instance_type": "vpc",
        "priority": 1
      }
    ],
    "cloud_connection_id": "a3bad42033b84e269e9bbdf67aa8e72b",
    "created_at": "2025-06-05T12:58:39.518Z",
    "description": "description",
    "destination": "192.168.0.0/24",
    "domain_id": "521bb3d98bed4c6c9ee8669bd0620f76",
    "id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
    "is_blackhole": false,
    "state": "AVAILABLE",
    "updated_at": "2025-06-05T12:58:39.518Z"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
