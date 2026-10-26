# ListDnsServers

This API is used to query the DNS server list.

- Service: CFW (CFW)
- API Version: v1
- Request: `GET /v1/{{project_id}}/dns/servers`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --enterprise_project_id
    optional    string    query    **Definition**
    Enterprise project ID. If you plan enterprise projects based on your organization's plan, each enterprise project will have such an ID. After this parameter is configured, you can filter assets by enterprise project. You can obtain the enterprise project ID by referring to [Obtaining an Enterprise Project ID](cfw_02_0027.xml).
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    0
  --fw_instance_id
    optional    string    query    **Definition**
    Firewall ID, which can be obtained by referring to [Obtaining a Firewall ID](cfw_02_0028.xml).
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --limit
    optional    integer    query    **Definition**
    Number of records displayed on each page.
    **Constraints**
    N/A
    **Range**
    1-1024
    **Default Value**
    N/A
  --offset
    optional    integer    query    **Definition**
    Offset, which specifies the start position of the record to be returned.
    **Constraints**
    N/A
    **Range**
    Greater than or equal to 0.
    **Default Value**
    0
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CFW ListDnsServers --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CFW ListDnsServers --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "fw_instance_id": "value",
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CFW ListDnsServers --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data.[N].id
    integer    **Definition**
    Domain name server ID.
    **Range**
    N/A
  data.[N].is_applied
    integer    **Definition**
    Whether the DNS server is applied.
    **Range**
    - **0**: no
    - **1**: yes
  data.[N].is_customized
    integer    **Definition**
    Whether the DNS server is user-defined.
    **Range**
    - **0**: no
    - **1**: yes
  data.[N].server_ip
    string    **Definition**
    IP address of the DNS server.
    **Range**
    N/A
  data.[N].status
    integer    **Definition**
    DNS server resolution status.
    **Range**
    **0**: The domain name resolution frequency is normal.
    **1**: The domain name resolution frequency is low.
    **2**: The domain name resolution is abnormal.
  data.[N].health_check_domain_name
    string    **Definition**
    Health check domain name.
    **Range**
    N/A
  total
    integer    **Definition**
    Total number of DNS servers.
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": [
    {
      "health_check_domain_name": "www.test1.com",
      "id": 7106,
      "is_applied": 1,
      "is_customized": 0,
      "server_ip": "114.114.114.114",
      "status": 2
    },
    {
      "health_check_domain_name": "www.test1.com",
      "id": 7111,
      "is_applied": 0,
      "is_customized": 0,
      "server_ip": "119.29.29.29",
      "status": 2
    },
    {
      "health_check_domain_name": "www.test1.com",
      "id": 7107,
      "is_applied": 1,
      "is_customized": 0,
      "server_ip": "223.5.5.5",
      "status": 2
    }
  ],
  "total": 3
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
