# UpdateDnsServers

This API is used to update the DNS server list.

- Service: CFW (CFW)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/dns/servers`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --fw_instance_id
    required    string    query    **Definition**
    Firewall ID, which can be obtained by referring to [Obtaining a Firewall ID](cfw_02_0028.xml).
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --enterprise_project_id
    optional    string    query    **Definition**
    Enterprise project ID. If you plan enterprise projects based on your organization's plan, each enterprise project will have such an ID. After this parameter is configured, you can filter assets by enterprise project. You can obtain the enterprise project ID by referring to [Obtaining an Enterprise Project ID](cfw_02_0027.xml).
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    0
  --dns_server.[N].is_applied
    required    integer    body    **Definition**
    Apply or not.
    **Constraints**
    N/A
    **Range**
    - **0**: no
    - **1**: yes
    **Default Value**
    N/A
  --dns_server.[N].is_customized
    required    integer    body    **Definition**
    Whether the DNS server is user-defined.
    **Constraints**
    N/A
    **Range**
    - **0**: no
    - **1**: yes
    **Default Value**
    N/A
  --dns_server.[N].server_ip
    required    string    body    **Definition**
    DNS server IP address, which can be obtained by calling the [API for querying the DNS server list](ListDnsServers.xml). Find the value in **data.server_ip** (The period [.] is used to separate different levels of objects).
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --health_check_domain_name
    optional    string    body    **Definition**
    Health check domain name, which can be obtained by calling the [API for querying the DNS server list](ListDnsServers.xml). Find the value in **data.health_check_domain_name** (The period [.] is used to separate different levels of objects).
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CFW UpdateDnsServers --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CFW UpdateDnsServers --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "dns_server": [
      {
        "is_applied": 1,
        "is_customized": 0,
        "server_ip": "8.8.8.8"
      }
    ],
    "health_check_domain_name": "string"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "fw_instance_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CFW UpdateDnsServers --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data.[N]
    array<string>    **Definition**
    DNS server list.
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": [
    "100.95.150.83",
    "114.114.114.114",
    "223.5.5.5",
    "223.6.6.6",
    "119.29.29.29",
    "8.8.8.8",
    "100.79.1.250",
    "100.79.1.240"
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "CFW.00109003",
  "error_msg": "{\"error_code\":\"00000012\"}"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
