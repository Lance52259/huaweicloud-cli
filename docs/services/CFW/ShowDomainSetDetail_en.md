# ShowDomainSetDetail

This API is used to view the details about a domain name group.

- Service: CFW (CFW)
- API Version: v1
- Request: `GET /v1/{{project_id}}/domain-set/{{domain_set_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --domain_set_id
    required    string    path    **Definition**
    Domain name group ID, which can be obtained by calling the [API for querying the domain name group list](ListDomainSets.xml). Find the value in **data.records.set_id** (The period [.] is used to separate different levels of objects).
    **Constraints**
    The URL domain name group cannot be resolved.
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

```bash
hcloud CFW ShowDomainSetDetail --cli-profile=profileName --project_id=value --domain_set_id=value --fw_instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  data.set_id
    string    **Definition**
    Domain name group ID.
    **Range**
    N/A
  data.name
    string    **Definition**
    Domain group name.
    **Range**
    N/A
  data.description
    string    **Definition**
    Domain group description.
    **Range**
    N/A
  data.ref_count
    integer    **Definition**
    Number of times a domain name group is referenced by rules.
    **Range**
    N/A
  data.domain_set_type
    integer    **Definition**
    Domain name group type.
    **Range**
    - **0**: application domain name group
    - **1**: network domain name group
  data.config_status
    integer    **Definition**
    Configuration status.
    **Range**
    - **-1**: not configured
    - **0**: Configuration failed.
    - **1**: The configuration is successful.
    - **2**: The configuration is in progress.
    - **3**: normal
    - **4**: The configuration is abnormal.
  data.rules.[N].id
    string    Rule ID
  data.rules.[N].name
    string    Rule name.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "config_status": 3,
    "domain_set_type": 0,
    "name": "Application group 2",
    "set_id": "7891eb51-009a-4e4e-ab15-e4290d9360b2"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
