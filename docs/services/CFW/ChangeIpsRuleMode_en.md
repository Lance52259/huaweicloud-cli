# ChangeIpsRuleMode

This API is used to change the IPS rule mode.

- Service: CFW (CFW)
- API Version: v1
- Request: `POST /v1/{{project_id}}/ips-rule/mode`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --enterprise_project_id
    optional    string    query    Enterprise project ID, which is the ID of a project planned based on organizations. You can obtain the enterprise project ID by referring to [Obtaining an Enterprise Project ID](cfw_02_0027.xml). If the enterprise project function is not enabled, the value is **0**.
  --ips_ids.[N]
    required    array<string>    body    IPS rule ID list. To obtain an IPS rule ID, [query the IPS rule list](ListIpsRules.xml) and check the value of **data.records.ips_id** (The period [.] is used to separate different levels of objects).
  --object_id
    required    string    body    Protected object ID.
  --status
    required    string    body    IPS rule status. It can be **OBSERVE** (observation), **ENABLE** (interception), **CLOSE** (disabled), **DEFAULT** (restored to default), or **ALL_DEFAULT** (globally restored to default).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CFW ChangeIpsRuleMode --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CFW ChangeIpsRuleMode --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "ips_ids": [
      {}
    ],
    "object_id": "string",
    "status": "OBSERVE"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CFW ChangeIpsRuleMode --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data.error_code
    string    Error code.
  data.error_msg
    string    Error information.
  data.group_id
    string    Group ID.
  data.id
    string    Firewall ID.
  data.ips_ids.[N]
    array<string>    IPS ID list.
  data.result
    boolean    Modification result.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "group_id": "e743cfaf-8164-4807-aa13-d893d83313cf",
    "id": "e743cfaf-8164-4807-aa13-d893d83313cf",
    "ips_ids": [
      "340724"
    ],
    "result": true
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
