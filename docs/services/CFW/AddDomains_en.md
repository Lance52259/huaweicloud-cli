# AddDomains

This API is used to add a domain name list.

- Service: CFW (CFW)
- API Version: v1
- Request: `POST /v1/{{project_id}}/domain-set/domains/{{set_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --set_id
    required    string    path    **Definition**
    Domain name group ID, which can be obtained by calling the [API for querying the domain name group list](ListDomainSets.xml). Find the value in **data.records.set_id** (The period [.] is used to separate different levels of objects).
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
  --fw_instance_id
    optional    string    query    **Definition**
    Firewall ID, which can be obtained by referring to [Obtaining a Firewall ID](cfw_02_0028.xml).
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --domain_names.[N].domain_name
    required    string    body    **Definition**
    Domain name.
    **Constraints**
    N/A
    **Range**
    Domain name format. Example: www.example.com
    **Default Value**
    N/A
  --fw_instance_id
    required    string    body    **Definition**
    Firewall instance ID, which is automatically generated after a CFW instance is created. You can obtain the ID by calling the [API for querying a firewall instance](ListFirewallDetail.xml).
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --object_id
    required    string    body    **Definition**
    Protected object ID, which is used to distinguish between Internet border protection and VPC border protection after a cloud firewall is created. You can obtain the ID by calling the [API for querying firewall instances](ListFirewallDetail.xml). Find the value in **data.records.protect_objects.object_id** (The period [.] is used to separate different levels of objects).
    **Constraints**
    If **type** is set to **0**, **object_id** is the ID of the protected object at the Internet border. If **type** is set to **1**, **object_id** is the ID of the protected object at the VPC border.  Here, a protected object ID whose **type** is **1** is used. You can obtain the value of **type** from **data.records.protect_objects.type** (The period [.] is used to separate different levels of objects).
    **Range**
    N/A
    **Default Value**
    N/A
  --domain_names.[N].description
    optional    string    body    **Definition**
    Domain name description.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

1. Run `hcloud CFW AddDomains --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CFW AddDomains --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "domain_names": [
      {
        "description": "value",
        "domain_name": "value"
      }
    ],
    "fw_instance_id": "value",
    "object_id": "value"
  },
  "path": {
    "project_id": "value",
    "set_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "fw_instance_id": "value"
  }
}
```

```bash
hcloud CFW AddDomains --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  data.id
    string    **Definition**
    Domain name group ID.
    **Range**
    N/A
  data.name
    string    **Definition**
    Domain group name.
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "id": "78719348-6d79-477e-acec-676a29842ab2",
    "name": "test26"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
