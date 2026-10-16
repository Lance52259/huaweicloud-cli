# UpdateInstanceReplicationPolicy

Update Image Synchronization Policy

- Service: SWR (SWR)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/instances/{{instance_id}}/replication/policies/{{policy_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Enterprise Repository Instance ID
  --policy_id
    required    integer    path    Synchronization Policy ID
  --enabled
    required    boolean    body    Whether to use, default is false
  --filters.[N].type
    required    string    body    Filter type, options are name or tag
  --filters.[N].value
    required    string    body    Regular expression corresponding to the filter type. For name, it matches namespace and artifact repository (e.g., library/**). For tag, it matches versions (e.g., **). Multiple regex patterns for repo and tag can be separated by commas and enclosed in curly braces, e.g., library/{test,test*,*test}.
  --name
    required    string    body    Policy name, consisting of 1-256 characters, including uppercase and lowercase letters, digits, Chinese characters, hyphens, and underscores.
  --repo_scope_mode
    required    string    body    Repository selection mode, regular or selection
  --trigger.type
    required    string    body    Trigger type. For aging rules, supports manual (manual) and scheduled (scheduled + manual). For synchronization policies, supports manual (manual), scheduled (scheduled + manual), and event-based (event-based + manual).For image signing policies, supports manual (manual), event-based (event-based + manual).
  --description
    optional    string    body    Policy description
  --dest_namespace
    optional    string    body    Target namespace name, default is empty
  --dest_registry.id
    optional    integer    body    The registry ID.
  --override
    optional    boolean    body    Whether to override, default is false
  --src_registry.id
    optional    integer    body    The registry ID.
  --trigger.trigger_settings.cron
    optional    string    body    Schedule settings, cron format '* * * * * *'. Cron is based on UTC time.
```

## Examples

1. Run `hcloud SWR UpdateInstanceReplicationPolicy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SWR UpdateInstanceReplicationPolicy --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "description": "value",
    "dest_namespace": "value",
    "dest_registry": {
      "id": 1
    },
    "enabled": true,
    "filters": [
      {
        "type": "value",
        "value": "value"
      }
    ],
    "name": "value",
    "override": true,
    "repo_scope_mode": "value",
    "src_registry": {
      "id": 1
    },
    "trigger": {
      "trigger_settings": {
        "cron": "value"
      },
      "type": "value"
    }
  },
  "path": {
    "instance_id": "value",
    "policy_id": 1,
    "project_id": "value"
  }
}
```

```bash
hcloud SWR UpdateInstanceReplicationPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Error response example (HTTP 400)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 401)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 404)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
