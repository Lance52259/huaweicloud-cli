# ListL7rules

This API is used to query the forwarding rules in the forwarding policy.

- Service: ELB (ELB)
- API Version: v2
- Request: `GET /v2/{{project_id}}/elb/l7policies/{{l7policy_id}}/rules`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --l7policy_id
    required    string    path    Specifies the forwarding policy ID.
  --admin_state_up
    optional    boolean    query    Specifies the administrative status of the forwarding rule. The value can be **true** or **false**. This parameter is reserved, and the default value is **true**.
  --compare_type
    optional    string    query    Specifies how requests are matched with the domain name or URL. The options are as follows:
    When **type** is set to **HOST_NAME**, the value of this parameter can only be the following: **EQUAL_TO**: exact match.
    When **type** is set to **PATH**, the value of this parameter can be one of the following: 
    + **REGEX**: regular expression match;
    + **STARTS_WITH**: prefix match;
    + **EQUAL_TO**: exact match.
  --id
    optional    string    query    Specifies the forwarding rule ID.
  --invert
    optional    boolean    query    Specifies whether reverse match is supported. The value can be **true** or **false**. This parameter is reserved and the default value is **false**.
  --key
    optional    string    query    Specifies the key of the match content. The default value is **null**. This parameter is reserved.
  --limit
    optional    integer    query    Specifies the number of forwarding rules on each page.
  --marker
    optional    string    query    Specifies the ID of the forwarding rule from which pagination query starts, that is, the ID of the last forwarding rule on the previous page. If this parameter is not specified, resources on the first page will be queried.
  --page_reverse
    optional    boolean    query    Specifies the page direction. The value can be **true** or **false**, and the default value is **false**. The last page in the list requested with **page_reverse** set to **false** will not contain the "next" link, and the last page in the list requested with **page_reverse** set to **true** will not contain the "previous" link.
  --provisioning_status
    optional    string    query    Specifies the provisioning status of the forwarding rule. The value can be **ACTIVE**, **PENDING_CREATE**, or **ERROR**. This parameter is reserved and the default value is **ACTIVE**.
  --type
    optional    string    query    Specifies the match type of a forwarding rule. **HOST_NAME**: matches the domain name in the request. **PATH**: matches the path in the request. The match type of forwarding rules in a forwarding policy must be unique.
  --value
    optional    string    query    Specifies the value of the match content. Note: + When **type** is set to **HOST_NAME**, the value can contain a maximum of 100 characters, contains only letters, digits, hyphens (-), and periods (.), and must start with a letter or digit. + When **type** is set to **PATH**, the value can contain a maximum of 128 characters. + When **compare_type** is set to **STARTS_WITH** or**EQUAL_TO**, the value must start with a slash (/) and can contain only letters, digits, and special characters: _~';@^-%#&$.*+?,=!:| \/()[]{}.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ELB ListL7rules/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ELB ListL7rules/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "l7policy_id": "value",
    "project_id": "value"
  },
  "query": {
    "admin_state_up": true,
    "compare_type": "value",
    "id": "value",
    "invert": true,
    "key": "value",
    "limit": 1,
    "marker": "value",
    "page_reverse": true,
    "provisioning_status": "value",
    "type": "value",
    "value": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ELB ListL7rules/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  rules.[N].id
    string    Specifies the forwarding rule ID.
  rules.[N].provisioning_status
    string    Specifies the provisioning status of the forwarding rule. This parameter is reserved. The default value is **ACTIVE**.
  rules.[N].tenant_id
    string    Specifies the ID of the project where the forwarding rule is used.
  rules.[N].project_id
    string    Specifies the ID of the project where the forwarding rule is used.
  rules.[N].admin_state_up
    boolean    Specifies the administrative status of the forwarding rule. This parameter is reserved. The default value is **true**.
  rules.[N].type
    string    Specifies the match content of a forwarding rule.
  rules.[N].compare_type
    string    Specifies how requests are matched with the domain name or URL. + If **type** is set to **HOST_NAME**, this parameter can only be set to **EQUAL_TO**. + If **type** is set to **PATH**, the value can be **REGEX**, **STARTS_WITH**, or **EQUAL_TO**.
  rules.[N].invert
    boolean    Specifies whether reverse matching is supported. The value is fixed at **false**. This parameter can be updated but the change remains invalid.
  rules.[N].key
    string    Specifies the key of the match content. This parameter will not take effect if **type** is set to **HOST_NAME** or **PATH**. This parameter can be updated but the change remains invalid.
  rules.[N].value
    string    Specifies the value of the match content. The value cannot contain spaces. Note: + When **type** is set to **HOST_NAME**, the value can contain a maximum of 100 characters, contains only letters, digits, hyphens (-), and periods (.), and must start with a letter or digit. + When **type** is set to **PATH**, the value can contain a maximum of 128 characters. + When **compare_type** is set to **STARTS_WITH** or**EQUAL_TO**, the value must start with a slash (/) and can contain only letters, digits, and special characters: _~';@^-%#&$.*+?,=!:| \/()[]{}.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "rules": [
    {
      "admin_state_up": true,
      "compare_type": "EQUAL_TO",
      "id": "67d8a8fa-b0dd-4bd4-a85b-671db19b2ef3",
      "invert": false,
      "key": null,
      "project_id": "a31d2bdcf7604c0faaddb058e1e08819",
      "provisioning_status": "ACTIVE",
      "tenant_id": "a31d2bdcf7604c0faaddb058e1e08819",
      "type": "HOST_NAME",
      "value": "www.test.com"
    },
    {
      "admin_state_up": true,
      "compare_type": "EQUAL_TO",
      "id": "f02b3bca-69d2-4335-a3fa-a8054e996213",
      "invert": false,
      "key": null,
      "project_id": "a31d2bdcf7604c0faaddb058e1e08819",
      "provisioning_status": "ACTIVE",
      "tenant_id": "a31d2bdcf7604c0faaddb058e1e08819",
      "type": "PATH",
      "value": "/aaa.html"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
