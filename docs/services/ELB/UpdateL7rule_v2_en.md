# UpdateL7rule

This API is used to update a specific forwarding rule.

- Service: ELB (ELB)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/elb/l7policies/{{l7policy_id}}/rules/{{l7rule_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --l7policy_id
    required    string    path    Specifies the ID of the forwarding policy to which the forwarding rule to be updated belongs.
  --l7rule_id
    required    string    path    Specifies the ID of the forwarding rule to be updated.
  --rule.admin_state_up
    optional    boolean    body    Specifies the administrative status of the forwarding rule. The value can be **true** or **false**. This parameter is reserved. The default value is **true**.
  --rule.compare_type
    optional    string    body    Specifies how requests are matched with the domain name or URL. The options are as follows:
    When **type** is set to **HOST_NAME**, the value of this parameter can only be the following: **EQUAL_TO**: exact match.
    When **type** is set to **PATH**, the value of this parameter can be one of the following: 
    + **REGEX**: regular expression match;
    + **STARTS_WITH**: prefix match;
    + **EQUAL_TO**: exact match.
  --rule.invert
    optional    boolean    body    Specifies whether reverse match is supported. The value can be **true** or **false**. This parameter is reserved and the default value is **false**.
  --rule.key
    optional    string    body    Specifies the key of the match content. The default value is **null**. This parameter is reserved.
  --rule.value
    optional    string    body    Specifies the value of the match content. The value cannot contain spaces. Note: + When **type** is set to **HOST_NAME**, the value can contain a maximum of 100 characters, contains only letters, digits, hyphens (-), and periods (.), and must start with a letter or digit. + When **type** is set to **PATH**, the value can contain a maximum of 128 characters. + When **compare_type** is set to **STARTS_WITH** or**EQUAL_TO**, the value must start with a slash (/) and can contain only letters, digits, and special characters: _~';@^-%#&$.*+?,=!:| \/()[]{}.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ELB UpdateL7rule/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ELB UpdateL7rule/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "rule": {
      "admin_state_up": true,
      "compare_type": "string",
      "invert": true,
      "key": "string",
      "value": "string"
    }
  },
  "path": {
    "l7policy_id": "value",
    "l7rule_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ELB UpdateL7rule/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  rule.id
    string    Specifies the forwarding rule ID.
  rule.provisioning_status
    string    Specifies the provisioning status of the forwarding rule. This parameter is reserved. The default value is **ACTIVE**.
  rule.tenant_id
    string    Specifies the ID of the project where the forwarding rule is used.
  rule.project_id
    string    Specifies the ID of the project where the forwarding rule is used.
  rule.admin_state_up
    boolean    Specifies the administrative status of the forwarding rule. This parameter is reserved. The default value is **true**.
  rule.type
    string    Specifies the match content of a forwarding rule.
  rule.compare_type
    string    Specifies how requests are matched with the domain name or URL. + If **type** is set to **HOST_NAME**, this parameter can only be set to **EQUAL_TO**. + If **type** is set to **PATH**, the value can be **REGEX**, **STARTS_WITH**, or **EQUAL_TO**.
  rule.invert
    boolean    Specifies whether reverse matching is supported. The value is fixed at **false**. This parameter can be updated but the change remains invalid.
  rule.key
    string    Specifies the key of the match content. This parameter will not take effect if **type** is set to **HOST_NAME** or **PATH**. This parameter can be updated but the change remains invalid.
  rule.value
    string    Specifies the value of the match content. The value cannot contain spaces. Note: + When **type** is set to **HOST_NAME**, the value can contain a maximum of 100 characters, contains only letters, digits, hyphens (-), and periods (.), and must start with a letter or digit. + When **type** is set to **PATH**, the value can contain a maximum of 128 characters. + When **compare_type** is set to **STARTS_WITH** or**EQUAL_TO**, the value must start with a slash (/) and can contain only letters, digits, and special characters: _~';@^-%#&$.*+?,=!:| \/()[]{}.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "rule": {
    "admin_state_up": true,
    "compare_type": "STARTS_WITH",
    "id": "01fe7a22-b15b-49c7-85a5-a71b75b89880",
    "invert": false,
    "key": null,
    "project_id": "060576782980d5762f9ec014dd2f1148",
    "provisioning_status": "ACTIVE",
    "tenant_id": "060576782980d5762f9ec014dd2f1148",
    "type": "PATH",
    "value": "/"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
