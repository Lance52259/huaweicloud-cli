# UpdateInstanceRoute

This API is used to update domain name route information in cloud mode.

- Service: WAF (WAF)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/waf/instance/{{instance_id}}/route`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    **Definition**
    Domain name ID.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --[N].cname
    optional    string    body    CNAME suffix of the WAF cluster.
  --[N].name
    optional    string    body    WAF cluster name.
  --[N].servers.[N].address
    optional    string    body    IP address of origin server accessed by the client.
  --[N].servers.[N].back_protocol
    optional    string    body    **Definition**
    Protocol used by WAF to forward client requests to the origin server of the protected domain name.
    **Constraints**
    N/A
    **Range**
     - **HTTP**: HTTP protocol
     - **HTTPS**: HTTPS protocol
    
    **Default Value**
    N/A
  --[N].servers.[N].port
    optional    integer    body    Port used by WAF to forward client requests to the origin server.
```

## Examples

1. Run `hcloud WAF UpdateInstanceRoute --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WAF UpdateInstanceRoute --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "cname": "value",
    "name": "value",
    "servers": [
      {
        "address": "value",
        "back_protocol": "value",
        "port": 1
      }
    ]
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud WAF UpdateInstanceRoute --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  [N].cname
    string    CNAME suffix of the WAF cluster.
  [N].name
    string    WAF cluster name.
  [N].servers.[N].back_protocol
    string    **Definition**
    Protocol used by WAF to forward client requests to the origin server of the protected domain name.
    **Constraints**
    N/A
    **Range**
     - **HTTP**: HTTP protocol
     - **HTTPS**: HTTPS protocol
    
    **Default Value**
    N/A
  [N].servers.[N].address
    string    IP address of origin server accessed by the client.
  [N].servers.[N].port
    integer    Port used by WAF to forward client requests to the origin server.
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "cname": "demo",
    "name": "Beijing",
    "servers": [
      {
        "address": "1.1.1.1",
        "back_protocol": "HTTP",
        "port": 80
      },
      {
        "address": "1.1.1.2",
        "back_protocol": "HTTP",
        "port": 80
      }
    ]
  },
  {
    "name": "Langfang",
    "servers": [
      {
        "address": "1.1.1.1",
        "back_protocol": "HTTP",
        "port": 80
      },
      {
        "address": "1.1.1.2",
        "back_protocol": "HTTP",
        "port": 80
      }
    ]
  },
  {
    "name": "Internal",
    "servers": [
      {
        "address": "1.1.1.1",
        "back_protocol": "HTTP",
        "port": 80
      },
      {
        "address": "1.1.1.2",
        "back_protocol": "HTTP",
        "port": 80
      }
    ]
  }
]
```
### Error response example (HTTP 400)

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 401)

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
