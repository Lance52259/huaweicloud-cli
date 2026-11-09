# ListCustomIngressPorts

This API is used to query the custom inbound ports of a gateway.

- Service: APIG (APIG)
- API Version: v2
- Request: `GET /v2/{{project_id}}/apigw/instances/{{instance_id}}/custom-ingress-ports`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Gateway ID, which can be obtained from the gateway information on the APIG console.
  --ingress_port
    optional    integer    query    Inbound port number. The value ranges from 1024 to 49151.
  --limit
    optional    integer    query    Number of items displayed on each page. A value less than or equal to 0 will be automatically converted to 20, and a value greater than 500 will be automatically converted to 500.
  --offset
    optional    integer    query    Offset from which the query starts. If the value is less than 0, it is automatically converted to 0.
  --protocol
    optional    string    query    Request protocol of inbound ports. 
    - HTTP: The inbound port uses HTTP. 
    - HTTPS: The inbound port uses HTTPS.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud APIG ListCustomIngressPorts/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud APIG ListCustomIngressPorts/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "ingress_port": 1,
    "limit": 1,
    "offset": 1,
    "protocol": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud APIG ListCustomIngressPorts/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  size
    integer    Length of the returned resource list.
  total
    integer    Number of resources that match the query conditions.
  ingress_port_infos.[N].ingress_port
    integer    Inbound port number. The value ranges from 1024 to 49151.
  ingress_port_infos.[N].ingress_port_id
    string    Inbound port ID.
  ingress_port_infos.[N].protocol
    string    Custom inbound port protocol. 
    - HTTP: The inbound port uses HTTP. 
    - HTTPS: The inbound port uses HTTPS.
  ingress_port_infos.[N].status
    string    The status of the custom inbound port. 
    - normal: The inbound port is normal. 
    - abnormal: The inbound port is abnormal and cannot be used.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "ingress_port_infos": [
    {
      "ingress_port": 8080,
      "ingress_port_id": "0ae98839d78043d8a6dff54d7cb096dc",
      "protocol": "HTTP",
      "status": "normal"
    }
  ],
  "size": 1,
  "total": 1
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "APIC.7102",
  "error_msg": "Incorrect token or token resolution failed"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "APIC.7106",
  "error_msg": "No permissions to request for the method"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "APIC.9000",
  "error_msg": "Failed to request internal service"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
