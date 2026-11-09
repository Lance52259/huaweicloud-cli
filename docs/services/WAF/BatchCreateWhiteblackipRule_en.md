# BatchCreateWhiteblackipRule

This API is used to add a blacklist/whitelist rule to multiple policies at once.

- Service: WAF (WAF)
- API Version: v1
- Request: `POST /v1/{{project_id}}/waf/rule/whiteblackip`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --enterprise_project_id
    optional    string    query    **Definition**
    Obtain the enterprise project ID by calling the **ListEnterpriseProject** API of Enterprise Project Management Service (EPS). To obtain the resource details in all enterprise projects of a user, set this parameter to **all_granted_eps**.
    **Constraints**
    N/A
    **Range**
     - **0**: the default enterprise project.
     - **all_granted_eps**: all enterprise projects.
     - *A specific enterprise project ID*: Enter a maximum of 36 characters.
    
    **Default Value**
    0
  --policyids
    optional    string    query    **Definition**
    Policy ID list. Obtain the policy ID by calling the **ListPolicy** API. Policies are separated by commas (,).
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --name
    required    string    body    **Definition**
    Rule name.
    **Constraints**
    Length range: [1, 256]
    **Range**
    N/A
    **Default Value**
    N/A
  --policy_ids.[N]
    required    array<string>    body    **Definition**
    IDs of policies to which rules are added. Obtain the policy ID by calling the **ListPolicy** API. Policies are separated by commas (,).
    **Constraints**
    Cannot be empty.
    **Range**
    N/A
    **Default Value**
    N/A
  --white
    required    integer    body    **Definition**
    Protective action.
    **Constraints**
    N/A
    **Range**
     - **0**: WAF blocks the requests that hit the rule.
     - **1**: WAF allows the requests that hit the rule.
     - **2**: WAF only logs the requests that hit the rule.
    **Default Value**
    N/A
  --addr
    optional    string    body    **Definition**
    IP address or IP address segment. Example: 42.123.120.66 or 42.123.120.0/16
    **Constraints**
    Either **addr** or **ip_group_id** must be specified. If both are specified, **addr** takes precedence.
    **Range**
    N/A
    **Default Value**
    N/A
  --description
    optional    string    body    Description of the blacklist or whitelist rule.
  --ip_group_id
    optional    string    body    **Definition**
    ID of an IP address group. You can go to the console and add an IP address group on the **Objects** > **Address Groups** page.
    **Constraints**
    Either **addr** or **ip_group_id** must be specified. If both are specified, **addr** takes precedence.
    **Range**
    N/A
    **Default Value**
    N/A
  --start
    optional    integer    body    Time when the rule starts to take effect. This field is valid only when the effective mode is set to **customize**. Enter a timestamp.
  --terminal
    optional    integer    body    Time when the rule becomes invalid. This field is valid only when the effective mode is set to **customize**. Enter a timestamp.
  --time_mode
    optional    string    body    **Definition**
    Activation mode
    **Constraints**
    N/A
    **Range**
    - **permanent**: The rule takes effect immediately.
    - **customize**: The rule takes effect at a specified time.
    **Default Value**
    permanent
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WAF BatchCreateWhiteblackipRule --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WAF BatchCreateWhiteblackipRule --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "addr": "string",
    "description": "string",
    "ip_group_id": "string",
    "name": "string",
    "policy_ids": [
      {}
    ],
    "start": 0,
    "terminal": 0,
    "time_mode": "permanent",
    "white": 0
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "policyids": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud WAF BatchCreateWhiteblackipRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Rule ID.
  name
    string    Name of the whitelist or blacklist rule.
  policyid
    string    Policy ID.
  addr
    string    IP address or IP address ranges in the blacklist or whitelist rule, for example, 42.123.120.66 or 42.123.120.0/16.
  white
    integer    Protective action
     - **0**: WAF blocks requests that hit the rule.
     - **1**: WAF allows requests that hit the rule.
     - **2**: WAF only records requests that hit the rule.
  time_mode
    string    The rule application method. Default value: **permanent**, indicating that the rule will be applied once it is configured.
  start
    integer    Time when the rule starts to take effect. This field is valid only when the effective mode is set to **customize**.
  terminal
    integer    Time when the rule becomes invalid. This field is valid only when the effective mode is set to **customize**.
  ip_group.id
    string    ID of an IP address group, which is automatically generated by the system when an IP address group is added.
  ip_group.name
    string    IP address group name.
  ip_group.size
    integer    Number of IP addresses or IP address segments in an IP address group.
  status
    integer    **Definition**
    Rule status, which is used to specify whether a rule is enabled or disabled.
    **Constraints**
    N/A
    **Range**
     - **0**: disabled
     - **1**: enabled
    **Default Value**
    N/A
  description
    string    Rule description.
  timestamp
    integer    Time a rule is created. The value is a 13-digit timestamp in millisecond.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "addr": "192.168.1.0/24,192.168.2.0/24",
  "id": "wbip-rule-001",
  "ip_group": {
    "id": "ip-group-001",
    "name": "Office IP address group."
  },
  "name": "Create a rule to allow office network IP addresses.",
  "policyid": "policy-wbip-202406",
  "status": 1,
  "time_mode": "permanent",
  "timestamp": 1717248000000,
  "white": 1
}
```
### Error response example (HTTP 400)

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 401)

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
