# CreateAccessControl

This API is used to configure access control rules.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/proxy/{{proxy_id}}/access-control`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type. The default value is **en-us**.
    **Range**
    - en-us
    - zh-cn
  --instance_id
    required    string    path    Instance ID, which is compliant with the UUID format.
  --proxy_id
    required    string    path    Proxy instance ID, which is compliant with the UUID format.
  --ip_list.[N].ip
    required    string    body    IP address or CIDR block.
  --type
    required    string    body    Access control method.
    Value:
    - **white**: whitelist
    - **black**: blacklist
  --ip_list.[N].description
    optional    string    body    Remarks. Character length: 0–50. Angle brackets (<>) are not allowed.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDB CreateAccessControl --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB CreateAccessControl --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "ip_list": [
      {
        "description": "string",
        "ip": "string"
      }
    ],
    "type": "black"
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
hcloud GaussDB CreateAccessControl --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  open_access_control
    boolean    Whether access control is enabled.
    Range:
    - **true**: enabled
    - **false**: disabled
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "open_access_control": false
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
