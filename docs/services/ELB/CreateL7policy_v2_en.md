# CreateL7policy

This API is used to add a forwarding policy to a listener.

- Service: ELB (ELB)
- API Version: v2
- Request: `POST /v2/{{project_id}}/elb/l7policies`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --l7policy.action
    required    string    body    Specifies whether requests are forwarded to another backend server group or redirected to an HTTPS listener. The value can be **REDIRECT_TO_POOL** or **REDIRECT_TO_LISTENER**.
  --l7policy.listener_id
    required    string    body    Specifies the ID of the listener to which the forwarding policy is added. If **action** is set to **REDIRECT_TO_POOL**, the listener's protocol must be **HTTP** or **TERMINATED_HTTPS**. If **action** is set to **REDIRECT_TO_LISTENER**, the listener's protocol must be **HTTP**.
  --l7policy.admin_state_up
    optional    boolean    body    Specifies the administrative status of the forwarding policy. This parameter is reserved. The default value is **true**.
  --l7policy.description
    optional    string    body    Specifies supplementary information about the forwarding policy.
  --l7policy.name
    optional    string    body    Specifies the forwarding policy name.
  --l7policy.position
    optional    integer    body    Specifies the forwarding policy priority. The value ranges from **1** to **100**. This parameter is reserved.
  --l7policy.redirect_listener_id
    optional    string    body    Specifies the ID of the listener to which requests are forwarded. This parameter is valid and mandatory only when **action** is set to **REDIRECT_TO_LISTENER**.
  --l7policy.redirect_pool_id
    optional    string    body    Specifies the ID of the backend server group to which the requests are forwarded. This parameter is valid and mandatory only when **action** is set to **REDIRECT_TO_POOL**.
  --l7policy.redirect_url
    optional    string    body    Specifies the URL to which the request is forwarded. This parameter is not available yet.
  --l7policy.rules.[N].admin_state_up
    optional    boolean    body    Specifies the administrative status of the forwarding rule. This parameter is reserved. The default value is **true**.
  --l7policy.rules.[N].compare_type
    optional    string    body    Specifies how requests are matched with the domain name or URL. + If **type** is set to **HOST_NAME**, this parameter can only be set to **EQUAL_TO**. + If **type** is set to **PATH**, the value can be **REGEX**, **STARTS_WITH**, or **EQUAL_TO**.
  --l7policy.rules.[N].invert
    optional    boolean    body    Specifies whether reverse match is supported. The value can be **true** or **false**. This parameter is reserved and the default value is **false**.
  --l7policy.rules.[N].key
    optional    string    body    Specifies the key of the match content. This parameter will not take effect if **type** is set to **HOST_NAME** or **PATH**. This parameter can be updated but the change remains invalid.
  --l7policy.rules.[N].type
    optional    string    body    Specifies the match content of a forwarding rule.
  --l7policy.rules.[N].value
    optional    string    body    Specifies the value of the match content. The value cannot contain spaces. Note: + When **type** is set to **HOST_NAME**, the value can contain a maximum of 100 characters, contains only letters, digits, hyphens (-), and periods (.), and must start with a letter or digit. + When **type** is set to **PATH**, the value is can contain a maximum of 128 characters. + When **compare_type** is set to **STARTS_WITH** or**EQUAL_TO**, the value must start with a slash (/) and can contain only letters, digits, and special characters: _~';@^-%#&$.*+?,=!:| \/()[]{}.
  --l7policy.tenant_id
    optional    string    body    Specifies the ID of the project where the forwarding policy is used.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ELB CreateL7policy/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ELB CreateL7policy/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "l7policy": {
      "action": "REDIRECT_TO_POOL",
      "admin_state_up": true,
      "description": "string",
      "listener_id": "string",
      "name": "string",
      "position": 0,
      "redirect_listener_id": "string",
      "redirect_pool_id": "string",
      "redirect_url": "string",
      "rules": [
        {
          "admin_state_up": true,
          "compare_type": "string",
          "invert": true,
          "key": "string",
          "type": "HOST_NAME",
          "value": "string"
        }
      ],
      "tenant_id": "string"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ELB CreateL7policy/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  l7policy.id
    string    Specifies the forwarding policy ID.
  l7policy.name
    string    Specifies the forwarding policy name.
  l7policy.rules.[N].id
    string    Specifies the resource ID.
  l7policy.action
    string    Specifies whether requests are forwarded to another backend server group or redirected to an HTTPS listener. The value can be **REDIRECT_TO_POOL** or **REDIRECT_TO_LISTENER**.
  l7policy.provisioning_status
    string    Specifies the provisioning status of the health check. This parameter is reserved. The default value is **ACTIVE**.
  l7policy.tenant_id
    string    Specifies the ID of the project where the forwarding policy is used.
  l7policy.project_id
    string    Specifies the ID of the project where the forwarding policy is used.
  l7policy.admin_state_up
    boolean    Specifies the administrative status of the forwarding policy. This parameter is reserved. The default value is **true**.
  l7policy.description
    string    Specifies supplementary information about the forwarding policy.
  l7policy.listener_id
    string    Specifies the ID of the listener to which the forwarding policy is added.
  l7policy.redirect_pool_id
    string    Specifies the ID of the backend server group to which the requests are forwarded. This parameter is valid only when **action** is set to **REDIRECT_TO_POOL**.
  l7policy.redirect_listener_id
    string    Specifies the ID of the listener to which requests are forwarded. This parameter is valid only when **action** is set to **REDIRECT_TO_LISTENER**.
  l7policy.redirect_url
    string    Specifies the URL to which the request is forwarded. This parameter is not available yet.
  l7policy.position
    integer    Specifies the forwarding policy priority. The value ranges from **1** to **100**. This parameter is reserved.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "l7policy": {
    "action": "REDIRECT_TO_LISTENER",
    "admin_state_up": true,
    "description": "",
    "id": "98da7cdb-64a8-40d8-bd1f-c5b1f48dbf07",
    "listener_id": "369f1208-ff1d-4f5a-a5e2-f1dc9c567a84",
    "name": "",
    "position": 100,
    "project_id": "601240b9c5c94059b63d484c92cfe308",
    "provisioning_status": "ACTIVE",
    "redirect_listener_id": "6edb5797-3615-4950-95eb-b60a8b1253a5",
    "redirect_pool_id": null,
    "redirect_url": null,
    "rules": [],
    "tenant_id": "601240b9c5c94059b63d484c92cfe308"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
