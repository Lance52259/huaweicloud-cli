# DisassociateIpFromPolicy

Disassociating Ip From Policy

- Service: AAD (AAD)
- API Version: v1
- Request: `POST /v1/cnad/policies/{{policy_id}}/unbind`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --policy_id
    required    string    path    policy id
  --id_list.[N]
    required    array<string>    body    the id list of protected ips
  --package_id
    required    string    body    package id
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud AAD DisassociateIpFromPolicy/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AAD DisassociateIpFromPolicy/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "id_list": [
      {}
    ],
    "package_id": "634f346e-a291-4124-a6be-ac57e6152463"
  },
  "path": {
    "policy_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud AAD DisassociateIpFromPolicy/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
