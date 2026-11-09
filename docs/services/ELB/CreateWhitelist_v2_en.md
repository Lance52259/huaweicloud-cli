# CreateWhitelist

This API is used to add a whitelist to control access to a specific listener. After a whitelist is added, only IP addresses in the whitelist can access the listener.

- Service: ELB (ELB)
- API Version: v2
- Request: `POST /v2/{{project_id}}/elb/whitelists`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --whitelist.listener_id
    required    string    body    Specifies the ID of the listener to which the whitelist is added.
  --whitelist.enable_whitelist
    optional    boolean    body    Specifies whether to enable whitelist function for access control. **true**: enabled; **false**: disabled.
  --whitelist.tenant_id
    optional    string    body    Specifies the ID of the project where the whitelist is used.
  --whitelist.whitelist
    optional    string    body    Specifies the IP addresses in the whitelist. The value can be an IP address, for example, **192.168.10.123**. It can also be a network segment, for example, **192.168.10.1/24**. Separate multiple values with commas (,).
    If this parameter is left empty, the default value is **null**.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ELB CreateWhitelist/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ELB CreateWhitelist/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "whitelist": {
      "enable_whitelist": true,
      "listener_id": "string",
      "tenant_id": "string",
      "whitelist": "string"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ELB CreateWhitelist/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  whitelist.id
    string    Specifies the whitelist ID.
  whitelist.tenant_id
    string    Specifies the ID of the project where the whitelist is used.
  whitelist.listener_id
    string    Specifies the ID of the listener to which the whitelist is added.
  whitelist.enable_whitelist
    boolean    Specifies whether to enable whitelist function for access control. **true**: enabled; **false**: disabled.
  whitelist.whitelist
    string    Specifies the IP addresses in the whitelist. The value can be an IP address, for example, **192.168.10.123**. It can also be a network segment, for example, **192.168.10.1/24**. Separate multiple values with commas (,).
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "whitelist": {
    "enable_whitelist": true,
    "id": "eabfefa3fd1740a88a47ad98e132d238",
    "listener_id": "eabfefa3fd1740a88a47ad98e132d238",
    "tenant_id": "eabfefa3fd1740a88a47ad98e132d238",
    "whitelist": "192.168.11.1,192.168.0.1/24,192.168.201.18/8,100.164.0.1/24"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
