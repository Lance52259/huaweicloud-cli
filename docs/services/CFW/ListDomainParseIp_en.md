# ListDomainParseIp

This API is used to obtain the DNS resolution result of a domain name.

- Service: CFW (CFW)
- API Version: v1
- Request: `GET /v1/{{project_id}}/domain/parse-ip-list/{{domain_address_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud CFW ListDomainParseIp --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CFW ListDomainParseIp --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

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

```bash
hcloud CFW ListDomainParseIp --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
