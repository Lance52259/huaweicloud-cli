# DisassociateIpFromPolicyV3

Disassociating Ip From Policy And Package

- Service: AAD (AAD)
- API Version: v1
- Request: `POST /v3/cnad/policies/{{policy_id}}/unbind`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --policy_id
    required    string    path    policy id
  --ip_list.[N]
    required    array<string>    body    the ip list of protected ips
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud AAD DisassociateIpFromPolicyV3/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AAD DisassociateIpFromPolicyV3/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "ip_list": [
      {}
    ]
  },
  "path": {
    "policy_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud AAD DisassociateIpFromPolicyV3/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
