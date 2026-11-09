# ImportIpBlacklist

This API is used to import an IP address blacklist. The IP address list is saved in the body of the request. The IP address list supports the following formats:
Single IP address, for example, 100.1.1.10
Consecutive IP address segment, for example, 80.1.1.3-80.1.1.30
CIDR block with a mask, for example, 6.6.6.0/24

- Service: CFW (CFW)
- API Version: v1
- Request: `POST /v1/{{project_id}}/ptf/ip-blacklist/import`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --fw_instance_id
    required    string    query    Firewall ID, which can be obtained by referring to [Obtaining a Firewall ID](cfw_02_0028.xml).
  --add_type
    optional    integer    body    Mode of importing the IP address blacklist: **0** (incremental import) or **1** (full import). The newly imported IP address blacklist will overwrite the existing IP address blacklist.
  --effect_scope.[N]
    optional    array<integer>    body    Effective scope: **1** (EIP), **2** (NAT), or **[1 2]** (EIP and NAT).
  --ip_blacklist
    optional    string    body    IP address list. The IP addresses can be separated by commas (,), semicolons (;), \r\n, \n), or \t.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CFW ImportIpBlacklist --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CFW ImportIpBlacklist --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "add_type": 0,
    "effect_scope": [
      {}
    ],
    "ip_blacklist": "string"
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
hcloud CFW ImportIpBlacklist --cli-profile=profileName --cli-jsonInput=request.json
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
