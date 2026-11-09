# CreateL7rule

This API is used to add a forwarding rule.

- Service: ELB (ELB)
- API Version: v2
- Request: `POST /v2/{{project_id}}/elb/l7policies/{{l7policy_id}}/rules`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --l7policy_id
    required    string    path    Specifies the forwarding policy ID.
  --rule.compare_type
    required    string    body    Specifies how requests are matched with the domain name or URL. + If **type** is set to **HOST_NAME**, this parameter can only be set to **EQUAL_TO**. + If **type** is set to **PATH**, the value can be **REGEX**, **STARTS_WITH**, or **EQUAL_TO**.
  --rule.type
    required    string    body    Specifies the match content of a forwarding rule.
  --rule.value
    required    string    body    Specifies the value of the match content. The value cannot contain spaces. Note: + When **type** is set to **HOST_NAME**, the value can contain a maximum of 100 characters, contains only letters, digits, hyphens (-), and periods (.), and must start with a letter or digit. + When **type** is set to **PATH**, the value can contain a maximum of 128 characters. + When **compare_type** is set to **STARTS_WITH** or**EQUAL_TO**, the value must start with a slash (/) and can contain only letters, digits, and special characters: _~';@^-%#&$.*+?,=!:| \/()[]{}.
  --rule.admin_state_up
    optional    boolean    body    Specifies the administrative status of the forwarding rule. This parameter is reserved. The default value is **true**.
  --rule.invert
    optional    boolean    body    Specifies whether reverse matching is supported.
    The value can be **true** or **false**. The default value is **false**.
    This parameter is reserved.
  --rule.key
    optional    string    body    Specifies the key of the match content. This parameter will not take effect if **type** is set to **HOST_NAME** or **PATH**. This parameter can be updated but the change remains invalid.
  --rule.tenant_id
    optional    string    body    Specifies the ID of the project where the forwarding rule is used.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ELB CreateL7rule/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ELB CreateL7rule/v2 --skeleton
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
      "tenant_id": "string",
      "type": "HOST_NAME",
      "value": "string"
    }
  },
  "path": {
    "l7policy_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ELB CreateL7rule/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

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

### Successful response example (HTTP 201)

```json
{
  "rule": {
    "admin_state_up": true,
    "compare_type": "EQUAL_TO",
    "id": "c6f457b8-bf6f-45d7-be5c-a3226945b7b1",
    "invert": false,
    "key": null,
    "project_id": "a31d2bdcf7604c0faaddb058e1e08819",
    "provisioning_status": "ACTIVE",
    "tenant_id": "a31d2bdcf7604c0faaddb058e1e08819",
    "type": "PATH",
    "value": "/bbb.html"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
