# ListDomainParseIp

This API is used to obtain the DNS resolution result of a domain name.

- Service: CFW (CFW)
- API Version: v1
- Request: `GET /v1/{{project_id}}/domain/parse-ip-list/{{domain_address_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --domain_address_id
    required    string    path    **Definition**
    Domain name ID. It can be obtained by calling the [API for querying the domain name list under a domain name group](ListDomains.xml). Find the value in **data.records.domain_address_id** (The period [.] is used to separate different levels of objects).
    **Constraints**
    This parameter is mandatory only for network domain name groups.
    **Range**
    N/A
    **Default Value**
    N/A
  --domain_set_id
    required    string    query    **Definition**
    Domain name group ID, which can be obtained by calling the [API for querying the domain name group list](ListDomainSets.xml). Find the value in **data.records.set_id** (The period [.] is used to separate different levels of objects).
    **Constraints**
    This parameter is mandatory only for network domain name groups.
    **Range**
    N/A
    **Default Value**
    N/A
  --fw_instance_id
    required    string    query    **Definition**
    Firewall ID, which can be obtained by referring to [Obtaining a Firewall ID](cfw_02_0028.xml).
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --address_type
    optional    integer    query    **Definition**
    Address type.
    **Constraints**
    N/A
    **Range**
    - **0**: ipv4
    - **1**: ipv6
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
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CFW ListDomainParseIp --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CFW ListDomainParseIp --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "domain_address_id": "value",
    "project_id": "value"
  },
  "query": {
    "address_type": 1,
    "domain_set_id": "value",
    "enterprise_project_id": "value",
    "fw_instance_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CFW ListDomainParseIp --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data.[N]
    array<string>    **Definition**
    Domain name resolution data, including the domain name IP address list.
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
