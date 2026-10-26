# ListClusterProtectPolicyTemplates

This API is used to query the cluster protection policy templates.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/container/clusters/protection-policy-templates`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --enterprise_project_id
    optional    string    query    **Definition**
    Enterprise project ID, which is used to filter assets in different enterprise projects. For details, see [Obtaining an Enterprise Project ID](hss_02_0027.xml).
    To query assets in all enterprise projects, set this parameter to **all_granted_eps**.
    **Constraints**
    You need to set this parameter only after the enterprise project function is enabled.
    **Range**
    The value can contain 1 to 256 characters.
    **Default Value**
    **0**: default enterprise project.
  --level
    optional    string    query    **Definition**
    Recommendation level.
    **Constraints**
    N/A
    **Range**
    The value contains 1 to 5 characters.
    **Default Value**
    N/A
  --limit
    optional    integer    query    **Definition**
    Number of records displayed on each page.
    **Constraints**
    N/A
    **Range**
    Value range: 10-200
    **Default Value**
    10
  --offset
    optional    integer    query    **Definition**
    Offset, which specifies the start position of the record to be returned.
    **Constraints**
    N/A
    **Range**
    The value range is 0 to 2,000,000.
    **Default Value**
    The default value is **0**.
  --tag
    optional    string    query    **Definition**
    Tag.
    **Constraints**
    N/A
    **Range**
    The value contains 1 to 2,048 characters.
    **Default Value**
    N/A
  --target_kind
    optional    string    query    **Definition**
    Types of resources that a policy template applies to. Multiple resource types are separated by semicolons (;).
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 255 characters.
    **Default Value**
    N/A
  --template_name
    optional    string    query    **Definition**
    Template name.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 64 characters.
    **Default Value**
    N/A
  --template_type
    optional    string    query    **Definition**
    Template type.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 16 characters.
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListClusterProtectPolicyTemplates --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListClusterProtectPolicyTemplates --skeleton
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
    "level": "value",
    "limit": 1,
    "offset": 1,
    "tag": "value",
    "target_kind": "value",
    "template_name": "value",
    "template_type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListClusterProtectPolicyTemplates --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    **Definition**
    Total number of policy templates.
    **Range**
    The value range is 0 to 9,223,372,036,854,775,807.
  data_list.[N].id
    string    **Definition**
    Template ID.
    **Range**
    The value can contain 0 to 128 characters.
  data_list.[N].template_name
    string    **Definition**
    Template name.
    **Range**
    Character length: 1 to 255
  data_list.[N].template_type
    string    **Definition**
    Template type.
    **Range**
    The value can contain 1 to 16 characters.
  data_list.[N].description
    string    **Definition**
    Description.
    **Range**
    The value can contain 0 to 2,048 characters.
  data_list.[N].target_kind
    string    **Definition**
    Types of resources that a policy template applies to. Multiple resource types are separated by semicolons (;).
    **Range**
    Character length: 1 to 255
  data_list.[N].tag
    string    **Definition**
    Tag.
    **Range**
    The value contains 0 to 2,048 characters.
  data_list.[N].level
    string    **Definition**
    Recommendation
    **Range**
    The value contains 1 to 6 characters.
  data_list.[N].constraint_template
    string    **Definition**
    Policy template content.
    **Range**
    1 to 65,535 characters
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "constraint_template": "xxx",
      "description": "string",
      "id": "string",
      "level": "v1",
      "tag": "string",
      "target_kind": "Deployment;ReplicaSet;CronJob",
      "template_name": "string",
      "template_type": "string"
    }
  ],
  "total_num": 10
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
