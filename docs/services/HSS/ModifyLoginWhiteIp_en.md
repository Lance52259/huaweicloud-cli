# ModifyLoginWhiteIp

This API is used to add, delete, edit, enable, or disable login IP addresses.

- Service: HSS (HSS)
- API Version: v5
- Request: `POST /v5/{{project_id}}/setting/login-white-ip`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --enterprise_project_id
    optional    string    query    **Definition**
    Enterprise project ID, which is used to filter assets in different enterprise projects. For details, see [Obtaining an Enterprise Project ID](hss_02_0027.xml).
    To query assets in all enterprise projects, set this parameter to **all_granted_eps**.
    **Constraints**
    You need to set this parameter only after the enterprise project function is enabled.
    **Range**
    The value can contain 1 to 256 characters.
    **Default Value**
    **0**: default enterprise project.
  --host_id_list.[N]
    required    array<string>    body    **Definition**
    Server list, which cannot be NULL. When deleting a whitelisted IP address or IP CIDR block, you need to set the server ID list to an empty list [].
    **Constraints**
    The value cannot be NULL.
    **Range**
    N/A
    **Default Value**
    N/A
  --white_ip
    required    string    body    **Definition**
    Whitelisted IP address or IP CIDR block. An IP CIDR block consists of an IP address and a mask, which are connected by a slash (/). A maximum of 10 IP addresses can be added to the SSH login IP address whitelist for a single account.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --enabled
    optional    boolean    body    **Definition**
    Whitelist status.
    **Constraints**
    N/A
    **Range**
    - **true**: enabled
      - **false**: disabled
    
    **Default Value**
    false
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ModifyLoginWhiteIp --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ModifyLoginWhiteIp --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "enabled": true,
    "host_id_list": [
      {}
    ],
    "white_ip": "value"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ModifyLoginWhiteIp --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
