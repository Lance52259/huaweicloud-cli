# UpdateIpList

This API is used to add IP addresses to an IP address group, or update the descriptions of existing IP addresses. This API cannot be used to delete IP addresses.
Note:
- 0.0.0.0 will be considered the same as 0.0.0.0/32. If you enter both 0.0.0.0 and 0.0.0.0/32, either one will be kept. 0:0:0:0:0:0:0:1 will be considered the same as ::1 and ::1/128. If you enter 0:0:0:0:0:0:0:1, ::1, and ::1/128, only one will be kept.
- Updating the entries defined by **ip_list** will affect all associated listeners.

[This API is not supported in **eu-nl** region.](tag:dt)

- Service: ELB (ELB)
- API Version: v3
- Request: `POST /v3/{{project_id}}/elb/ipgroups/{{ipgroup_id}}/iplist/create-or-update`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --ipgroup_id
    required    string    path    **Definition**: Specifies the ID of an IP address group.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --ipgroup.description
    optional    string    body    **Definition**: Specifies remarks about the IP address group.
    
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
    
    **Range**: N/A
    
    **Default value**: N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ELB UpdateIpList/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ELB UpdateIpList/v3 --skeleton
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
      "name": "test_ipg"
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
hcloud ELB UpdateIpList/v3 --cli-profile=profileName --cli-jsonInput=request.json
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
    "created_at": "2021-11-29T10:40:30Z",
    "description": "",
    "id": "353d6c3b-aca0-40b7-a059-fad8b20419e7",
    "ip_list": [
      {
        "description": "test update ip0",
        "ip": "192.168.1.120"
      },
      {
        "description": "test update ip2",
        "ip": "192.168.1.122"
      },
      {
        "description": "test",
        "ip": "192.168.1.123"
      }
    ],
    "listeners": [
      {
        "id": "acef0c4d-3bd5-4cd0-8d83-c53e5b1fd652"
      },
      {
        "id": "edb23879-5511-4412-8b7b-9574de7a1295"
      }
    ],
    "name": "test_ipg",
    "project_id": "060576798a80d5762fafc01a9b5eedc7",
    "updated_at": "2022-12-05T13:14:01Z"
  },
  "request_id": "46d0dcbec23987f1429491731dce0feb"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
