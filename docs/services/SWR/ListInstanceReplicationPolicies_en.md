# ListInstanceReplicationPolicies

Get List of Image Synchronization Policies

- Service: SWR (SWR)
- API Version: v2
- Request: `GET /v2/{{project_id}}/instances/{{instance_id}}/replication/policies`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Enterprise Repository Instance ID
  --limit
    optional    integer    query    Number of results to return, default is 10, maximum is 100. **Note: offset and limit parameters must be used together, offset must be 0 or a multiple of limit.**
  --name
    optional    string    query    Name, fuzzy query
  --offset
    optional    integer    query    Starting index, default value is 0. **Note: offset and limit parameters must be used together, offset must be 0 or a multiple of limit.**
  --order_column
    optional    string    query    Sorting field, supports created_at, updated_at, name, default is created_at
  --order_type
    optional    string    query    Sorting method, supports desc, asc, default desc; Note: order_type needs to be used with order_column
  --registry_id
    optional    integer    query    Repository ID
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SWR ListInstanceReplicationPolicies --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SWR ListInstanceReplicationPolicies --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "name": "value",
    "offset": 1,
    "order_column": "value",
    "order_type": "value",
    "registry_id": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SWR ListInstanceReplicationPolicies --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  policies.[N].id
    integer    Policy ID
  policies.[N].name
    string    Policy name
  policies.[N].description
    string    Policy description
  policies.[N].src_registry.id
    integer    The registry ID.
  policies.[N].dest_registry.id
    integer    The registry ID.
  policies.[N].dest_namespace
    string    Target namespace name, default is empty
  policies.[N].dest_namespace_replace_count
    integer    During image replication, for multi-path image names, you can optimize the repository directory structure by setting the replacement level. The supported values are -1, 0, 1, 2, and 3. If dest_namespace_replace_count is not specified, the default value is -1. Assume that the original image path is a/b/c/d/img, where a is the namespace of the original image and the target namespace is ns. The effects of different replacement levels are as follows:
    -1: Replace all levels: 'a/b/c/d/img' -> 'ns/img'
    0: No replacement: 'a/b/c/d/img' -> 'ns/a/b/c/d/img'
    1: Replace 1 level: 'a/b/c/d/img' -> 'ns/b/c/d/img'
    2: Replace 2 levels: 'a/b/c/d/img' -> 'ns/c/d/img'
    3: Replace 3 levels: 'a/b/c/d/img' -> 'ns/d/img'
  policies.[N].filters.[N].type
    string    Filter type, options are name or tag
  policies.[N].filters.[N].value
    string    Regular expression corresponding to the filter type. For name, it matches namespace and artifact repository (e.g., library/**). For tag, it matches versions (e.g., **). Multiple regex patterns for repo and tag can be separated by commas and enclosed in curly braces, e.g., library/{test,test*,*test}.
  policies.[N].repo_scope_mode
    string    Repository scope mode
  policies.[N].trigger.type
    string    Trigger type. For aging rules, supports manual (manual) and scheduled (scheduled + manual). For synchronization policies, supports manual (manual), scheduled (scheduled + manual), and event-based (event-based + manual).For image signing policies, supports manual (manual), event-based (event-based + manual).
  policies.[N].trigger.trigger_settings.cron
    string    Schedule settings, cron format '* * * * * *'. Cron is based on UTC time.
  policies.[N].override
    boolean    Whether to override
  policies.[N].enabled
    boolean    Whether to use
  policies.[N].created_at
    string    Creation time
  policies.[N].updated_at
    string    Update time
  total
    integer    Total number of synchronization policies
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "policies": [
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
      "trigger": {
        "trigger_settings": {
          "cron": ""
        },
        "type": "manual"
      },
      "updated_at": "2020-12-03T11:55:14.338485Z"
    }
  ],
  "total": 10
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
