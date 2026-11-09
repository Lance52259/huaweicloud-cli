# UpgradeProxyVersion

This API is used to upgrade the kernel version of a proxy instance.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/proxy/{{proxy_id}}/upgrade-version`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type. Default value: **en-us**.
    Value:
    - **en-us**
    - **zh-cn**
  --instance_id
    required    string    path    Instance ID, which is compliant with the UUID format.
  --proxy_id
    required    string    path    Proxy instance ID, which is compliant with the UUID format.
  --source_version
    required    string    body    Source kernel version.
  --target_version
    required    string    body    Target kernel version.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDB UpgradeProxyVersion --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB UpgradeProxyVersion --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "source_version": "2.23.12.000",
    "target_version": "2.24.03.000"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value",
    "proxy_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDB UpgradeProxyVersion --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  update_result.[N].instance_id
    string    Instance ID.
  update_result.[N].workflow_id
    string    Workflow ID.
  update_result.[N].state
    string    Upgrade delivery status code returned by the agent. By default, the status code is returned.
  update_result.[N].error_message
    string    Error message.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "update_result": [
    {
      "error_message": null,
      "state": "ACCEPT",
      "workflow_id": "375ac6a4-2788-4e45-83bf-8a9d2324317f"
    },
    {
      "error_message": "Upgrade failed due to insufficient subnet ip",
      "state": "REJECT",
      "workflow_id": "375ac6a4-2788-4e45-83be-8a9d2324327f"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
