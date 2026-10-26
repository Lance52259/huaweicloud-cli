# ListIpsWhitelists

This API is used to query details about the IPS whitelist.

- Service: CFW (CFW)
- API Version: v1
- Request: `GET /v1/{{project_id}}/cfw/{{fw_instance_id}}/ips/whitelist`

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
  --limit
    required    integer    query    **Definition** 
    Page size.
    **Constraints** 
    N/A 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  --offset
    required    integer    query    **Definition** 
    Offset.
    **Constraints** 
    N/A 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  --dest_address
    optional    string    query    **Definition** 
    Destination address.
    **Constraints** 
    N/A 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  --name
    optional    string    query    **Definition** 
    Whitelist name.
    **Constraints** 
    N/A 
    **Range**
    N/A 
    **Default Value** 
    N/A
  --source_address
    optional    string    query    **Definition**
    Whitelist source address.
    **Constraints**
    N/A 
    **Range**
    N/A 
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CFW ListIpsWhitelists --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CFW ListIpsWhitelists --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "fw_instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "dest_address": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "source_address": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CFW ListIpsWhitelists --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data.limit
    integer    **Definition**
    Number of records on each page.
    **Range**
    N/A
  data.offset
    integer    **Definition**
    Offset.
    **Range**
    N/A
  data.total
    integer    **Definition**
    Total number.
    **Range**
    N/A
  data.records.[N].source_address
    string    **Definition**
    Whitelist source address.
    **Constraints**
    N/A 
    **Range**
    N/A 
    **Default Value**
    N/A
  data.records.[N].dest_address
    string    **Definition**
    Destination address.
    **Range**
    N/A
  data.records.[N].name
    string    **Definition**
    Whitelist name.
    **Range**
    N/A
  data.records.[N].list_id
    string    **Definition**
    IPS whitelist ID.
    **Range**
    N/A
  data.records.[N].effective_scopes.[N]
    array<string>    **Definition**
    Application scope: NAT, EIP, VPC, and the VGW information in the Huawei Cloud Stack scenario.
    **Range**
    N/A
  data.records.[N].ips_id
    string    **Definition**
    Application scope: IPS rule ID. **all** indicates all IPS rules.
    **Range**
    N/A
  data.records.[N].ip_version
    integer    **Definition**
    IP address type.
    **Range**
    **4**: IPv4
    **6**: IPv6
  data.records.[N].description
    string    **Definition**
    Whitelist description.
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "limit": 1024,
    "offset": 0,
    "records": [
      {
        "dest_address": "0.0.0.0/0",
        "effective_scopes": [
          "EIP"
        ],
        "ip_version": 4,
        "list_id": "76fad07b-8304-486f-b802-943be05a3122",
        "name": "test-001",
        "source_address": "0.0.0.0/0"
      },
      {
        "dest_address": "8.8.8.0/32",
        "effective_scopes": [
          "EIP"
        ],
        "ip_version": 4,
        "list_id": "4bf99009-e595-4cd4-bde1-e88c18861ec5",
        "name": "test-002",
        "source_address": "8.8.8.0/32"
      }
    ],
    "total": 2
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
