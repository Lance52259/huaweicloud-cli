# UpdateIpsWhitelist

This API is used to update the IPS whitelist.

- Service: CFW (CFW)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/cfw/{{fw_instance_id}}/ips/whitelist/{{list_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud CFW UpdateIpsWhitelist --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CFW UpdateIpsWhitelist --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "description": "value",
    "dest_address": "value",
    "effective_scopes": [
      {}
    ],
    "ip_version": 1,
    "ips_id": "value",
    "name": "value",
    "source_address": "value"
  },
  "path": {
    "fw_instance_id": "value",
    "list_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud CFW UpdateIpsWhitelist --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
