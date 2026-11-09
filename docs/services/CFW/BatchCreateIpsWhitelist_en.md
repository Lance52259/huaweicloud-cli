# BatchCreateIpsWhitelist

This API is used to add IPS whitelist items in batches.

- Service: CFW (CFW)
- API Version: v1
- Request: `POST /v1/{{project_id}}/cfw/{{fw_instance_id}}/ips/whitelist/batch-create`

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
  --ips_white_list_dto_list.[N].dest_address
    required    string    body    **Definition** 
    Destination address.
    **Constraints** 
    N/A 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  --ips_white_list_dto_list.[N].effective_scopes.[N]
    required    array<string>    body    **Definition**
    Application scope: NAT, EIP, VPC, and the VGW information in the Huawei Cloud Stack scenario.
    **Constraints**
    N/A 
    **Range**
    N/A 
    **Default Value** 
    N/A
  --ips_white_list_dto_list.[N].ip_version
    required    integer    body    **Definition**
    IP address type.
    **Constraints**
    N/A 
    **Range**
    **4**: IPv4
    **6**: IPv6
    **Default Value** 
    N/A
  --ips_white_list_dto_list.[N].name
    required    string    body    **Definition** 
    Whitelist name.
    **Constraints** 
    N/A 
    **Range**
    N/A 
    **Default Value** 
    N/A
  --ips_white_list_dto_list.[N].source_address
    required    string    body    **Definition** 
    Source address.
    **Constraints** 
    N/A 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  --ips_white_list_dto_list.[N].description
    optional    string    body    **Definition** 
    Whitelist description.
    **Constraints** 
    N/A 
    **Range**
    N/A 
    **Default Value** 
    N/A
  --ips_white_list_dto_list.[N].ips_id
    optional    string    body    **Definition** 
    IPS rule ID. The value **all** indicates all IPS rules.
    **Constraints** 
    N/A 
    **Range**
    N/A 
    **Default Value** 
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CFW BatchCreateIpsWhitelist --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CFW BatchCreateIpsWhitelist --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "ips_white_list_dto_list": [
      {
        "description": "string",
        "dest_address": "string",
        "effective_scopes": [
          {}
        ],
        "ip_version": 0,
        "ips_id": "string",
        "name": "string",
        "source_address": "string"
      }
    ]
  },
  "path": {
    "fw_instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CFW BatchCreateIpsWhitelist --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data.list_ids.[N]
    array<string>    **Definition**
    Whitelist ID list.
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "list_ids": [
      "76fad07b-8304-486f-b802-943be05a3122"
    ]
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
