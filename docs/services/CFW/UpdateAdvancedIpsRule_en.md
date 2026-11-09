# UpdateAdvancedIpsRule

This API is used to update a frequency IPS rule.

- Service: CFW (CFW)
- API Version: v1
- Request: `POST /v1/{{project_id}}/advanced-ips-rule`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --enterprise_project_id
    optional    string    query    Enterprise project ID, which is the ID of a project planned based on organizations. You can obtain the enterprise project ID by referring to [Obtaining an Enterprise Project ID](cfw_02_0027.xml). If the enterprise project function is not enabled, the value is **0**.
  --fw_instance_id
    optional    string    query    Firewall ID, which can be obtained by referring to [Obtaining a Firewall ID](cfw_02_0028.xml).
  --ips_rule_id
    required    string    body    Advanced IPS rule ID.
  --ips_rule_type
    required    integer    body    IPS rule type: **0** (sensitive directory scan), or **1** (reverse Xshell).
  --object_id
    required    string    body    Protected object ID.
  --status
    required    integer    body    Frequency-based IPS rule status: **0** (disabled), **1** (enabled).
  --action
    optional    integer    body    Action: **0** (only record logs), **1** (block sessions), **2** (block IP addresses).
  --param
    optional    string    body    JSON string containing special parameters.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CFW UpdateAdvancedIpsRule --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CFW UpdateAdvancedIpsRule --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "action": 0,
    "ips_rule_id": "string",
    "ips_rule_type": 0,
    "object_id": "string",
    "param": "string",
    "status": 0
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
hcloud CFW UpdateAdvancedIpsRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data.id
    string    Data ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "id": "7d453586-524f-4a1d-a827-34d80389378f"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
