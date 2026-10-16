# UpgradeProxyVersion

This API is used to upgrade the kernel version of a proxy instance.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/proxy/{{proxy_id}}/upgrade-version`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud GaussDB UpgradeProxyVersion --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB UpgradeProxyVersion --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "source_version": "value",
    "target_version": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value",
    "proxy_id": "value"
  }
}
```

```bash
hcloud GaussDB UpgradeProxyVersion --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
