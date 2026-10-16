# ShowInstanceReplicationPolicy

Get Image Synchronization Policy Details

- Service: SWR (SWR)
- API Version: v2
- Request: `GET /v2/{{project_id}}/instances/{{instance_id}}/replication/policies/{{policy_id}}`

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
    required    integer    path    Policy ID
```

## Examples

```bash
hcloud SWR ShowInstanceReplicationPolicy --cli-profile=profileName --project_id=value --instance_id=value --policy_id=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    integer    Policy ID
  name
    string    Policy name
  description
    string    Policy description
  src_registry.id
    integer    The registry ID.
  dest_registry.id
    integer    The registry ID.
  dest_namespace
    string    Target namespace name, default is empty
  filters.[N].type
    string    Filter type, options are name or tag
  filters.[N].value
    string    Regular expression corresponding to the filter type. For name, it matches namespace and artifact repository (e.g., library/**). For tag, it matches versions (e.g., **). Multiple regex patterns for repo and tag can be separated by commas and enclosed in curly braces, e.g., library/{test,test*,*test}.
  repo_scope_mode
    string    Repository scope mode
  trigger.type
    string    Trigger type. For aging rules, supports manual (manual) and scheduled (scheduled + manual). For synchronization policies, supports manual (manual), scheduled (scheduled + manual), and event-based (event-based + manual).For image signing policies, supports manual (manual), event-based (event-based + manual).
  trigger.trigger_settings.cron
    string    Schedule settings, cron format '* * * * * *'. Cron is based on UTC time.
  override
    boolean    Whether to override
  enabled
    boolean    Whether to use
  created_at
    string    Creation time
  updated_at
    string    Update time
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "created_at": "2020-12-03T11:55:14.338485Z",
  "description": "",
  "dest_namespace": "",
  "dest_registry": {
    "id": 11
  },
  "enabled": true,
  "filters": [
    {
      "type": "name",
      "value": "root"
    },
    {
      "type": "tag",
      "value": "**"
    }
  ],
  "id": 20,
  "name": "asfdf",
  "override": true,
  "repo_scope_mode": "regular",
  "src_registry": {
    "id": 0
  },
  "trigger": {
    "trigger_settings": {
      "cron": ""
    },
    "type": "manual"
  },
  "updated_at": "2020-12-03T11:55:14.338485Z"
}
```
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
