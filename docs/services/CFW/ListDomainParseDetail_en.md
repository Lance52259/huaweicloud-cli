# ListDomainParseDetail

This API is used to check the validity of a domain name.

- Service: CFW (CFW)
- API Version: v1
- Request: `GET /v1/{{project_id}}/domain/parse/{{domain_name}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --domain_name
    required    string    path    **Definition**
    Domain name.
    **Constraints**
    Domain name format. Example: www.example.com
    **Range**
    N/A
    **Default Value**
    N/A
  --address_type
    optional    integer    query    **Definition**
    Internet protocol type of an IP address, which is specified by the customer.
    **Constraints**
    N/A
    **Range**
    **0**: IPv4
    **1**: IPv6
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
  --fw_instance_id
    optional    string    query    **Definition**
    Firewall ID, which can be obtained by referring to [Obtaining a Firewall ID](cfw_02_0028.xml).
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CFW ListDomainParseDetail --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CFW ListDomainParseDetail --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "domain_name": "value",
    "project_id": "value"
  },
  "query": {
    "address_type": 1,
    "enterprise_project_id": "value",
    "fw_instance_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CFW ListDomainParseDetail --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data.[N]
    array<string>    **Definition**
    IP address list for domain name resolution.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": [
    "192.168.88.85",
    "192.168.88.50",
    "192.168.88.22",
    "192.168.88.87",
    "192.168.88.86",
    "192.168.5.1",
    "192.168.88.88",
    "192.168.88.90",
    "192.168.88.83",
    "192.168.88.84"
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "CFW.00109004",
  "error_msg": "HTTP request error."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
