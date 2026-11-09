# AddDomainSet

This API is used to add a domain name group.

- Service: CFW (CFW)
- API Version: v1
- Request: `POST /v1/{{project_id}}/domain-set`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --fw_instance_id
    required    string    query    **Definition**
    Firewall ID. This field has been deprecated.
    **Definition**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --enterprise_project_id
    optional    string    query    **Definition**
    Enterprise project ID. The ID is the enterprise project ID planned based on organization conditions. You can obtain the enterprise project ID by referring to [How Do I Obtain an Enterprise Project ID](cfw_02_0027.xml).
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    0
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
    Firewall ID, which can be obtained by referring to [Obtaining a Firewall ID](cfw_02_0028.xml).
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --name
    required    string    body    **Definition**
    Domain group name.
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
  --description
    optional    string    body    **Definition**
    Domain group description.
    **Constraints**
    N/A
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
  --domain_set_type
    optional    integer    body    **Definition**
    Domain name group type.
    **Constraints**
    N/A
    **Range**
    - **0**: application domain name group
    - **1**: network domain name group
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CFW AddDomainSet --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CFW AddDomainSet --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "description": "string",
    "domain_names": [
      {
        "description": "string",
        "domain_name": "string"
      }
    ],
    "domain_set_type": 0,
    "fw_instance_id": "string",
    "name": "string",
    "object_id": "string"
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
hcloud CFW AddDomainSet --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
    "id": "e43db369-a863-45ed-8850-58d6b571b1ab",
    "name": "test"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
