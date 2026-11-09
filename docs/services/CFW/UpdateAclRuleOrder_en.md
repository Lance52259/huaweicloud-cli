# UpdateAclRuleOrder

This API is used to set the priority of an ACL protection rule.

- Service: CFW (CFW)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/acl-rule/order/{{acl_rule_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --acl_rule_id
    required    string    path    **Definition**:
    Rule ID, which can be obtained by calling the [API for querying protection rules](ListAclRules.xml). Find the value in **data.records.rule_id** (The period [.] is used to separate different levels of objects).
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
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
    **Default
  --bottom
    optional    integer    body    **Definition**:
    Whether a rule is pinned at the bottom.
    **Constraints**:
    N/A
    **Range**:
    **0**: not pinned; **1**: pinned
    **Default Value**:
    N/A
  --dest_rule_id
    optional    string    body    **Definition**:
    ID of the target rule. After it is configured, the added rules will be placed after this rule. This parameter cannot be left blank when the added rule is not pinned on top, and can be left blank when the added rule is pinned on top. The rule ID can be obtained by calling the [API for querying protection rules](ListAclRules.xml). Find the value in **data.records.rule_id** (The period [.] is used to separate different levels of objects).
    **Constraints**:
    If the added rule is not pinned on top, the rule ID specified here must be valid.
    **Range**:
    N/A
    **Default Value**:
    N/A
  --top
    optional    integer    body    **Definition**:
    Whether a rule is pinned on top.
    **Constraints**:
    N/A
    **Range**:
    **0**: not pinned; **1**: pinned
    **Default Value**:
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CFW UpdateAclRuleOrder --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CFW UpdateAclRuleOrder --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "bottom": 0,
    "dest_rule_id": "string",
    "top": 0
  },
  "path": {
    "acl_rule_id": "value",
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
hcloud CFW UpdateAclRuleOrder --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data.id
    string    **Definition**:
    ID of the moved rule.
    **Range**:
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "id": "ffe9af47-d893-483b-86e3-ee5242e8cb15"
  }
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "00200005",
  "error_msg": "Object not found."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
