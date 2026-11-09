# UpdateIpGroup

This API is used to update an IP address group. All IP entries in the IP address group will be overwritten, and those that are not included in the **ip_list** parameter in the request body will be removed.
Each IP address group can contain single IP addresses, IP address ranges, and CIDR blocks. Both IPv4 and IPv6 addresses are supported. Each IP address range must be in the format of *ip*-*ip*, for example, 10.12.3.1-10.12.3.10. 

Note:
- 0.0.0.0 will be considered the same as 0.0.0.0/32. If you enter both 0.0.0.0 and 0.0.0.0/32, either one will be kept. 0:0:0:0:0:0:0:1 will be considered the same as ::1 and ::1/128. If you enter 0:0:0:0:0:0:0:1, ::1, and ::1/128, only one will be kept.
- Updating the entries defined by **ip_list** will affect all associated listeners.

[IP address groups are not supported in the **eu-nl** region. Please do not use it.](tag:dt)

- Service: ELB (ELB)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/elb/ipgroups/{{ipgroup_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --ipgroup_id
    required    string    path    **Definition**: Specifies the ID of the IP address group to be updated.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --ipgroup.description
    optional    string    body    **Definition**: Provides supplementary information about an IP address group.
    
    **Constraints**: N/A
    
    **Range**: 0 to 255 characters.
    
    **Default value**: N/A
  --ipgroup.ip_list.[N].description
    optional    string    body    **Definition**: Specifies remarks about the IP address group.
    
    **Constraints**: N/A
    
    **Range**: 0 to 255 characters.
    
    **Default value**: N/A
  --ipgroup.ip_list.[N].ip
    optional    string    body    **Definition**: Specifies the IP entries in the IP address group.
    
    **Constraints**: N/A
    
    **Range**: Each entry can be an IP address, IP address range, or CIDR block. Each IP address range must be in the format of *ip*-*ip*, for example, 192.168.1.2-192.168.2.253 or 2001:0DB8:02de::0e12-2001:0DB8:02de::0e13. Both IPv4 and IPv6 addresses are supported. The end IP address must be greater than the start IP address.
    
    **Default value**: N/A
    
    [IPv6 is unsupported. The value cannot be an IPv6 address.](tag:dt)
  --ipgroup.name
    optional    string    body    **Definition**: Specifies the name of an IP address group.
    
    **Constraints**: N/A
    
    **Range**: 0 to 255 characters.
    
    **Default value**: N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ELB UpdateIpGroup/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ELB UpdateIpGroup/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "ipgroup": {
      "description": "string",
      "ip_list": [
        {
          "description": "string",
          "ip": "string"
        }
      ],
      "name": "string"
    }
  },
  "path": {
    "ipgroup_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ELB UpdateIpGroup/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  ipgroup.id
    string    **Definition**: Specifies the ID of an IP address group.
    
    **Range**: N/A
  ipgroup.name
    string    **Definition**: Specifies the name of an IP address group.
    
    **Range**: N/A
  ipgroup.description
    string    **Definition**: Provides supplementary information about an IP address group.
    
    **Range**: N/A
  ipgroup.ip_list.[N].ip
    string    **Definition**: Specifies the IP entries in the IP address group.
    
    **Range**: Each IP address range must be in the format of *ip*-*ip*, for example, 192.168.1.2-192.168.2.253 or 2001:0DB8:02de::0e12-2001:0DB8:02de::0e13. The end IP address must be greater than the start IP address.
    
    [IPv6 is unsupported. The value cannot be an IPv6 address.](tag:dt)
  ipgroup.ip_list.[N].description
    string    **Definition**: Provides remarks about the IP address group.
    
    **Range**: 0 to 255 characters.
  ipgroup.listeners.[N].id
    string    **Definition**: Specifies the listener ID.
    
    **Range**: N/A
  ipgroup.project_id
    string    **Definition**: Specifies the project ID of the IP address group.
    
    **Range**: N/A
  ipgroup.enterprise_project_id
    string    **Definition**: Specifies the ID of the enterprise project.
    
    **Range**:
    - **0**: The resource belongs to the default enterprise project.
    - A string in UUID format indicates a non-default enterprise project.
    
    [This parameter is unsupported. Please do not use it.](tag:dt,hcso_dt)
  ipgroup.created_at
    string    **Definition**: Specifies the time when the IP address group was created.
    
    **Range**: The value must be a UTC time in the *yyyy-MM-dd'T'HH:mm:ss'Z'* format.
  ipgroup.updated_at
    string    **Definition**: Specifies the time when the IP address group was updated.
    
    **Range**: The value must be a UTC time in the *yyyy-MM-dd'T'HH:mm:ss'Z'* format.
  request_id
    string    **Definition**: Specifies the request ID.
    
    **Range**: The value is automatically generated, and can contain characters including digits, lowercase letters, and hyphens (-).
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "ipgroup": {
    "created_at": "2018-01-16T03:19:16",
    "description": "",
    "id": "8722e0e0-9cc9-4490-9660-8c9a5732fbb0",
    "ip_list": [
      {
        "description": "",
        "ip": "192.168.1.123"
      },
      {
        "description": "test_ip",
        "ip": "192.168.3.0/24"
      }
    ],
    "listeners": [
      {
        "id": "88f9c079-29cb-435a-b98f-0c5c0b90c2bd"
      },
      {
        "id": "2f4c9644-d5d2-4cf8-a3c0-944239a4f58c"
      }
    ],
    "name": "test_ipg",
    "project_id": "45977fa2dbd7482098dd68d0d8970117",
    "updated_at": "2018-01-16T03:19:16"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
