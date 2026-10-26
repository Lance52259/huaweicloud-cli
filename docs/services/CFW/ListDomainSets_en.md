# ListDomainSets

This API is used to query the domain name group list.

- Service: CFW (CFW)
- API Version: v1
- Request: `GET /v1/{{project_id}}/domain-sets`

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
  --limit
    required    integer    query    **Definition**
    Number of records displayed on each page.
    **Constraints**
    N/A
    **Range**
    1-1024
    **Default Value**
    N/A
  --object_id
    required    string    query    **Definition**
    Protected object ID, which is used to distinguish between Internet border protection and VPC border protection after a cloud firewall is created. You can obtain the ID by calling the [API for querying firewall instances](ListFirewallDetail.xml). Find the value in **data.records.protect_objects.object_id** (The period [.] is used to separate different levels of objects).
    **Constraints**
    If **type** is set to **0**, **object_id** is the ID of the protected object at the Internet border. If **type** is set to **1**, **object_id** is the ID of the protected object at the VPC border.  Here, a protected object ID whose **type** is **1** is used. You can obtain the value of **type** from **data.records.protect_objects.type** (The period [.] is used to separate different levels of objects).
    **Range**
    N/A
    **Default Value**
    N/A
  --offset
    required    integer    query    **Definition**
    Offset, which specifies the start position of the record to be returned.
    **Constraints**
    N/A
    **Range**
    The value is no less than **0**.
    **Default Value**
    0
  --config_status
    optional    integer    query    **Definition**
    Configuration status.
    **Constraints**
    N/A
    **Range**
    - **-1**: not configured
    - **0**: Configuration failed.
    - **1**: The configuration is successful.
    - **2**: The configuration is in progress.
    - **3**: normal
    - **4**: The configuration is abnormal.
    **Default Value**
    N/A
  --domain_set_type
    optional    integer    query    **Definition**
    Domain name group type.
    **Constraints**
    N/A
    **Range**
    - **0**: application domain name group
    - **1**: network domain name group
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
  --key_word
    optional    string    query    **Definition**
    Keyword, which can be the domain name group name or description.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CFW ListDomainSets --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CFW ListDomainSets --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "config_status": 1,
    "domain_set_type": 1,
    "enterprise_project_id": "value",
    "fw_instance_id": "value",
    "key_word": "value",
    "limit": 1,
    "object_id": "value",
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CFW ListDomainSets --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data.limit
    integer    **Definition**
    Number of records displayed on each page.
    **Range**
    1-1024
  data.offset
    integer    **Definition**
    Offset, which specifies the start position of the record to be returned.
    **Range**
    The value is no less than **0**.
  data.total
    integer    **Definition**
    Total number of domain name groups.
    **Range**
    The value is no less than **0**.
  data.records.[N].set_id
    string    **Definition**
    Domain name group ID.
    **Range**
    N/A
  data.records.[N].name
    string    **Definition**
    Domain group name.
    **Range**
    N/A
  data.records.[N].description
    string    **Definition**
    Domain group description.
    **Range**
    N/A
  data.records.[N].ref_count
    integer    **Definition**
    Number of times a domain name group is referenced by rules.
    **Range**
    N/A
  data.records.[N].domain_set_type
    integer    **Definition**
    Domain name group type.
    **Range**
    - **0**: application domain name group
    - **1**: network domain name group
  data.records.[N].config_status
    integer    **Definition**
    Configuration status.
    **Range**
    - **-1**: not configured
    - **0**: Configuration failed.
    - **1**: The configuration is successful.
    - **2**: The configuration is in progress.
    - **3**: normal
    - **4**: The configuration is abnormal.
  data.records.[N].rules.[N].id
    string    Rule ID
  data.records.[N].rules.[N].name
    string    Rule name.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "limit": 50,
    "offset": 0,
    "records": [
      {
        "config_status": 3,
        "description": "",
        "domain_set_type": 0,
        "name": "ccdd",
        "ref_count": 0,
        "rules": [],
        "set_id": "e43db369-a863-45ed-8850-58d6b571b1ab"
      }
    ],
    "total": 1
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
