# SwitchGaussMySqlProxyEip

This API is used to bind an EIP to or unbind an EIP from a proxy instance.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/instances/{{instance_id}}/proxy/{{proxy_id}}/bind`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type. Default value: **en-us**.
    Value:
    - **en-us**
    - **zh-cn**
  --instance_id
    required    string    path    Instance ID, which uniquely identifies an instance. The value contains 36 characters with a suffix of **in07**. Only letters and digits are allowed.
  --proxy_id
    required    string    path    Proxy instance ID, which uniquely identifies a proxy instance. The value contains 36 characters with a suffix of **po01**. Only letters and digits are allowed.
  --bind
    required    string    body    Whether the request is to bind an EIP.
    
    Value:
    - **true**: The request is to bind an EIP.
    - **false**: The request is to unbind an EIP.
  --public_ip
    required    string    body    EIP to be bound.
  --public_ip_id
    optional    string    body    EIP ID. This parameter is mandatory for binding an EIP but not for unbinding it.
```

## Examples

1. Run `hcloud GaussDB SwitchGaussMySqlProxyEip --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB SwitchGaussMySqlProxyEip --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "bind": "value",
    "public_ip": "value",
    "public_ip_id": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value",
    "proxy_id": "value"
  }
}
```

```bash
hcloud GaussDB SwitchGaussMySqlProxyEip --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    Workflow ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": "success"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
