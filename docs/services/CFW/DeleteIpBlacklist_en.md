# DeleteIpBlacklist

Delete the imported IP address blacklist of the traffic filtering function with a specified effective scope. For the standard edition, only the IP address blacklist whose effective scope is EIP is available. For the professional edition, the IP address blacklist whose effective scope is EIP and NAT is available.

- Service: CFW (CFW)
- API Version: v1
- Request: `DELETE /v1/{{project_id}}/ptf/ip-blacklist`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --fw_instance_id
    required    string    query    Firewall ID, which can be obtained by referring to [Obtaining a Firewall ID](cfw_02_0028.xml).
  --effect_scope.[N]
    optional    array<integer>    body    Effective scope: **1** (the effective scope for deletion is EIP), **2** (the effective scope for deletion is NAT), **1,2** (the effective scope for deletion is EIP and NAT)
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CFW DeleteIpBlacklist --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CFW DeleteIpBlacklist --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "effect_scope": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "fw_instance_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CFW DeleteIpBlacklist --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  
    object    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
{}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
