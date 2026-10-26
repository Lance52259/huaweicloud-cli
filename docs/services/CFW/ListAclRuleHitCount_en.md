# ListAclRuleHitCount

This API is used to obtain the number of rule hits.

- Service: CFW (CFW)
- API Version: v1
- Request: `POST /v1/{{project_id}}/acl-rule/count`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --enterprise_project_id
    optional    string    query    **Definition**:
    Enterprise project ID. If you plan enterprise projects based on your organization's plan, each enterprise project will have such an ID. After this parameter is configured, you can filter assets by enterprise project. You can obtain the enterprise project ID by referring to [Obtaining an Enterprise Project ID](cfw_02_0027.xml).
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    0
  --fw_instance_id
    optional    string    query    **Definition**:
    Firewall ID. It is a unique ID generated after a firewall instance is created. You can obtain the firewall ID by referring to [Obtaining a Firewall ID](cfw_02_0028.xml).
    **Constraints**:
    N/A
    **Range**:
    32-bit UUID
    **Default Value**:
    N/A
  --rule_ids.[N]
    required    array<string>    body    List of rule IDs. You can obtain the rule IDs by calling the [API for querying protection rules](ListAclRules.xml). Find the value in **data.records.rule_id** (The period [.] is used to separate different levels of objects).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CFW ListAclRuleHitCount --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CFW ListAclRuleHitCount --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "rule_ids": [
      {}
    ]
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
hcloud CFW ListAclRuleHitCount --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data.limit
    integer    **Definition**:
    Number of records displayed on each page.
    **Range**:
    1-1024
  data.offset
    integer    **Definition**:
    Offset: The start position of the returned records. The value must be a number.
    **Range**:
    The value must be greater than or equal to 0. The default value is 0.
  data.total
    integer    **Definition**:
    Obtain the total number of rule hits.
    **Range**:
    N/A
  data.records.[N].rule_id
    string    **Definition**:
    Rule ID
    **Range**:
    N/A
  data.records.[N].rule_hit_count
    integer    **Definition**:
    Number of hits of a rule. When an ACL rule is triggered, the number of hits of the corresponding rule ID increases by one.
    **Range**:
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "limit": 1,
    "offset": 1,
    "records": [
      {
        "rule_hit_count": 0,
        "rule_id": "59ff6bd9-0a76-41ec-9650-380086069965"
      }
    ],
    "total": 1
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
