# CreateInstanceReplicationPolicy

Create Image Synchronization Policy

- Service: SWR (SWR)
- API Version: v2
- Request: `POST /v2/{{project_id}}/instances/{{instance_id}}/replication/policies`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Enterprise Repository Instance ID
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
  --dest_namespace_replace_count
    optional    integer    body    During image replication, for multi-path image names, you can optimize the repository directory structure by setting the replacement level. The supported values are -1, 0, 1, 2, and 3. If dest_namespace_replace_count is not specified, the default value is -1. Assume that the original image path is a/b/c/d/img, where a is the namespace of the original image and the target namespace is ns. The effects of different replacement levels are as follows:
    -1: Replace all levels: 'a/b/c/d/img' -> 'ns/img'
    0: No replacement: 'a/b/c/d/img' -> 'ns/a/b/c/d/img'
    1: Replace 1 level: 'a/b/c/d/img' -> 'ns/b/c/d/img'
    2: Replace 2 levels: 'a/b/c/d/img' -> 'ns/c/d/img'
    3: Replace 3 levels: 'a/b/c/d/img' -> 'ns/d/img'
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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SWR CreateInstanceReplicationPolicy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SWR CreateInstanceReplicationPolicy --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "description": "string",
    "dest_namespace": "string",
    "dest_namespace_replace_count": 0,
    "dest_registry": {
      "id": 0
    },
    "enabled": true,
    "filters": [
      {
        "type": "string",
        "value": "string"
      }
    ],
    "name": "string",
    "override": true,
    "repo_scope_mode": "string",
    "src_registry": {
      "id": 0
    },
    "trigger": {
      "trigger_settings": {
        "cron": "string"
      },
      "type": "manual"
    }
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SWR CreateInstanceReplicationPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  id
    integer    Policy ID
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "id": 1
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
