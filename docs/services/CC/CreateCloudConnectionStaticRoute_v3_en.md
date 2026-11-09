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
  --static_route.attachments.[N]
    required    array<string>    body    The next hop attachments.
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
        {}
      ],
      "description": "description",
      "destination": "192.168.0.0/24",
      "is_blackhole": true,
      "segment_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b"
    }
  },
  "path": {
    "cloud_connection_id": "b3983675-4c10-46b0-b451-ab2280b025d5",
    "domain_id": "f87a4b574ba18fbc43fcbdccdcdf48944caa"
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

Successful response (HTTP 202) fields:

```text
  request_id
    string    Request ID.
  static_route.id
    string    Instance ID.
  static_route.domain_id
    string    ID of the account that the instance belongs to.
  static_route.cloud_connection_id
    string    Cloud connection ID.
  static_route.segment_id
    string    Cloud connection segment ID.
  static_route.description
    string    Resource description. Angle brackets (<>) are not allowed.
  static_route.state
    string    Cloud connection static route status.
    - **AVAILABLE**
    - **CREATING**
    - **UPDATING**
    - **DELETING**
    - **FAILED**
    - **DELETED**
  static_route.created_at
    string    Time when the resource was created. The UTC time is in the *yyyy-MM-ddTHH:mm:ss* format.
  static_route.updated_at
    string    Time when the resource was updated. The UTC time must be in the *yyyy-MM-ddTHH:mm:ss* format.
  static_route.destination
    string    Destination.
  static_route.attachments.[N]
    array<string>    The next hop attachments.
  static_route.is_blackhole
    boolean    Whether the route is a blackhole route. The default value is **false**.
```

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
