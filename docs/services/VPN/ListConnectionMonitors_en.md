# ListConnectionMonitors

This API is used to query the list of VPN connection monitors.

- Service: VPN (VPN)
- API Version: v5
- Request: `GET /v5/{{project_id}}/connection-monitors`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --enterprise_project_id.[N]
    optional    array<string>    query    Specifies an enterprise project ID.
  --vpn_connection_id
    optional    string    query    Specifies a VPN connection ID.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VPN ListConnectionMonitors --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VPN ListConnectionMonitors --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id.[N]": [
      "value1"
    ],
    "vpn_connection_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud VPN ListConnectionMonitors --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  connection_monitors
    array    VPN connection monitoring list.
  connection_monitors.destination_ip
    string    Specifies the destination address to be monitored.
  connection_monitors.id
    string    Specifies the ID of a VPN connection monitor.
  connection_monitors.proto_type
    string    Specifies the protocol used by NQA. It is a reserved field. Currently, the default value **icmp** is used.
  connection_monitors.source_ip
    string    Specifies the source address to be monitored.
  connection_monitors.status
    string    Specifies the status of a VPN connection monitor.
  connection_monitors.type
    string    Specifies the type of objects to be monitored. The value can only be **gateway**.
  connection_monitors.vpn_connection_id
    string    Specifies the ID of the VPN connection to be monitored.
  request_id
    string    Specifies a request ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "connection_monitors": [
    {
      "destination_ip": "string",
      "id": "string",
      "proto_type": "string",
      "source_ip": "string",
      "status": "string",
      "type": "string",
      "vpn_connection_id": "string"
    }
  ],
  "request_id": "string"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
