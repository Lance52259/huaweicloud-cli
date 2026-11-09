# SwitchGaussMySqlProxyEip

This API is used to bind an EIP to or unbind an EIP from a proxy instance.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/instances/{{instance_id}}/proxy/{{proxy_id}}/bind`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDB SwitchGaussMySqlProxyEip --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB SwitchGaussMySqlProxyEip --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "bind": "string",
    "public_ip": "string",
    "public_ip_id": "string"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value",
    "proxy_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDB SwitchGaussMySqlProxyEip --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
