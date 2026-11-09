# BatchDeleteAclRules

This API is used to delete ACL rules in batches.

- Service: CFW (CFW)
- API Version: v1
- Request: `DELETE /v1/{{project_id}}/acl-rule`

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
  --object_id
    required    string    body    **Definition**:
    Protected object ID, which is used to distinguish between Internet border protection and VPC border protection after a CFW is created. You can obtain the ID by calling the [API for querying firewall instances](ListFirewallDetail.xml). Find the value in **data.records.protect_objects.object_id** (The period [.] is used to separate different levels of objects).
    **Constraints**:
    If **type** is set to 0, **object_id** indicates the protected object ID of the Internet border. If **type** is set to **1**, **object_id** indicates the protected object ID of the VPC border. The value of **type** can be obtained from **data.records.protect_objects.type** (The period [.] is used to separate different levels of objects).
    **Range**:
    32-bit UUID
    **Default Value**:
    N/A
  --rule_ids.[N]
    required    array<string>    body    **Definition**:
    Rule ID list, which is the ID list transferred when rules are deleted in batches. Rule IDs can be obtained by calling the [API for querying protection rules](ListAclRules.xml). Find the value in **data.records.rule_id** (The period [.] is used to separate different levels of objects).
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CFW BatchDeleteAclRules --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CFW BatchDeleteAclRules --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "object_id": "string",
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
hcloud CFW BatchDeleteAclRules --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data.responseDatas.[N].name
    string    **Definition**:
    Names of the ACL rules to be deleted in batches.
    **Range**:
    N/A
  data.responseDatas.[N].id
    string    **Definition**:
    IDs of ACLs to be deleted in batches.
    **Range**:
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "responseDatas": [
      {
        "id": "0475c516-0e41-4caf-990b-0c504eebd73f",
        "name": "test"
      },
      {
        "id": "8662868e-fe7e-4dfc-bfb1-ca4d73081ca6",
        "name": "test2"
      }
    ]
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
