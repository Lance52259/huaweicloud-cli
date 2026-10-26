# UpdateListener

This API is used to update a listener.

- Service: GA (GA)
- API Version: v1
- Request: `PUT /v1/listeners/{{listener_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --listener_id
    required    string    path    Specifies the listener ID.
  --listener.client_affinity
    optional    string    body    Specifies the client affinity. The value can be one of the following:
    - **Source IP address**: Requests from the same IP address are forwarded to the same endpoint.
    - **NONE**: Requests are evenly forwarded across the endpoints.
  --listener.description
    optional    string    body    Specifies the information about the listener. The value can contain 0 to 255 characters. The following characters are not allowed: <>
  --listener.name
    optional    string    body    Specifies the listener name. The name can contain 1 to 64 characters. Only letters, digits, and hyphens (-) are allowed.
  --listener.port_ranges.[N].from_port
    optional    integer    body    Specifies the start port number.
  --listener.port_ranges.[N].to_port
    optional    integer    body    Specifies the end port number.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GA UpdateListener --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GA UpdateListener --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "listener": {
      "client_affinity": "value",
      "description": "value",
      "name": "value",
      "port_ranges": [
        {
          "from_port": 1,
          "to_port": 1
        }
      ]
    }
  },
  "path": {
    "listener_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GA UpdateListener --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "listener": {
    "accelerator_id": "ac1bf54f-6a23-4074-af77-800648d25bc8",
    "client_affinity": "SOURCE_IP",
    "created_at": "2019-01-08T01:21:37.151Z",
    "description": "listener description new",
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
    "name": "listenerNameNew",
    "port_ranges": [
      {
        "from_port": 5000,
        "to_port": 5200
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
