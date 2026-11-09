# ListNodes

This API is used to query nodes of a DDM instance.

- Service: DDM (DDM)
- API Version: v1
- Request: `GET /v1/{{project_id}}/instances/{{instance_id}}/nodes`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    DDM instance ID.
  --limit
    optional    integer    query    Number of records displayed on each page. The value is greater than 0 and not greater than 128. The default value is 128.
  --offset
    optional    integer    query    Which page the server starts returning items. The start value cannot be less than 0. The default value is 0.
```

## Examples

```bash
hcloud DDM ListNodes --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  limit
    integer    Number of records displayed on each page.
  nodes.[N].group_id
    string    group ID.
  nodes.[N].ip
    string    ip
  nodes.[N].node_id
    string    node ID.
  nodes.[N].port
    string    Port
  nodes.[N].status
    string    node status.
  offset
    integer    Which page the server starts returning items.
  total
    integer    Number of DDM instance nodes.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "limit": 128,
  "nodes": [
    {
      "ip": "192.168.0.160",
      "node_id": "4a2b97b7f5e3462c9c78aae93b46ed83no09",
      "port": "5066",
      "status": "normal"
    }
  ],
  "offset": 0,
  "total": 1
}
```
### Error response example (HTTP 400)

```json
{
  "errCode": "DBS.280001",
  "externalMessage": "Parameter error."
}
```
### Error response example (HTTP 500)

```json
{
  "errCode": "DBS.200412",
  "externalMessage": "Server failure."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
