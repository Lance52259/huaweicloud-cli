# UpdateIpsWhitelist

This API is used to update the IPS whitelist.

- Service: CFW (CFW)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/cfw/{{fw_instance_id}}/ips/whitelist/{{list_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --fw_instance_id
    required    string    path    **Definition**
    Firewall ID. It is a unique ID generated after a firewall instance is created. You can obtain the firewall ID by referring to [Obtaining a Firewall ID](cfw_02_0028.xml).
    **Constraints**
    N/A
    **Range**
    32-bit UUID.
    **Default Value**
    N/A
  --list_id
    required    string    path    **Definition**
    Whitelist ID.
    **Constraints** 
    N/A 
    **Range**
    N/A 
    **Default Value**
    N/A
  --dest_address
    required    string    body    **Definition** 
    Destination address.
    **Constraints** 
    N/A 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  --effective_scopes.[N]
    required    array<string>    body    **Definition**
    Application scope: NAT, EIP, VPC, and the VGW information in the Huawei Cloud Stack scenario.
    **Constraints**
    N/A 
    **Range**
    N/A 
    **Default Value** 
    N/A
  --ip_version
    required    integer    body    **Definition**
    IP address type.
    **Constraints**
    N/A 
    **Range**
    **4**: IPv4
    **6**: IPv6
    **Default Value** 
    N/A
  --name
    required    string    body    **Definition** 
    Whitelist name.
    **Constraints** 
    N/A 
    **Range**
    N/A 
    **Default Value** 
    N/A
  --source_address
    required    string    body    **Definition**
    Whitelist source address.
    **Constraints**
    N/A 
    **Range**
    N/A 
    **Default Value**
    N/A
  --description
    optional    string    body    **Definition** 
    Whitelist description.
    **Constraints** 
    N/A 
    **Range**
    N/A 
    **Default Value** 
    N/A
  --ips_id
    optional    string    body    **Definition** 
    IPS rule ID. If this parameter is not specified, all IPS rules are used by default.
    **Constraints** 
    N/A 
    **Range**
    N/A 
    **Default Value** 
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CFW UpdateIpsWhitelist --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CFW UpdateIpsWhitelist --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "description": "string",
    "dest_address": "string",
    "effective_scopes": [
      {}
    ],
    "ip_version": 0,
    "ips_id": "string",
    "name": "string",
    "source_address": "string"
  },
  "path": {
    "fw_instance_id": "value",
    "list_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CFW UpdateIpsWhitelist --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data.ips_whitelist_id
    string    **Definition**
    Whitelist ID.
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
