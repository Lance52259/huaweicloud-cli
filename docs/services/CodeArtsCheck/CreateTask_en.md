# CreateTask

Create a check task but do not execute it.

- Service: CodeArtsCheck (CodeArtsCheck)
- API Version: v2
- Request: `POST /v2/{{project_id}}/task`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --git_branch
    required    string    body    Repository Branch
  --git_url
    required    string    body    Repository address
  --language.[N]
    required    array<string>    body    Check language. The value is in array format and can be cpp,java,js,python,php,css,html,go,typescript,csharp.
  --access_token
    optional    string    body    Token of a user who has permission on the repository.
  --check_type.[N]
    optional    array<string>    body    Check type, in array format. The default value is source.
  --enable_fossbot
    optional    boolean    body    Indicates whether to enable fossbot check. By default, fossbot check is disabled.
  --endpoint_id
    optional    string    body    Specifies the endpoint ID of the user who has the repository permission.
  --inc_config.action
    optional    string    body    Webhook event status, which can be open, close, or update.
  --inc_config.event_type
    optional    string    body    Webhook triggering event type. The options are merge_request and push_request.
  --inc_config.git_source_branch
    optional    string    body    Incrementally check code source branches.
  --inc_config.git_target_branch
    optional    string    body    Incrementally check the code target branch.
  --inc_config.merge_id
    optional    string    body    Unique ID of an MR.
  --inc_config.parent_task_id
    optional    string    body    ID of the parent task to be associated. This parameter is required for pipeline creation or MR creation.
  --inc_config.title
    optional    string    body    MR Title
  --resource_pool_id
    optional    string    body    Specifies the resource pool ID, which can be obtained from the resource pool management page.
  --rule_sets.[N].language
    optional    string    body    Check the language. cpp,java,js,python,php,css,html,go,typescript is supported.
  --rule_sets.[N].ruleset_id
    optional    string    body    Rule set ID, which needs to be obtained from the web page.
  --task_type
    optional    string    body    Check type. The value can be full or inc. full indicates full check, and inc indicates MR check.
  --username
    optional    string    body    Name of the user who has the permission to access the repository.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsCheck CreateTask --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsCheck CreateTask --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "access_token": "testxxxxtest",
    "check_type": [
      {}
    ],
    "enable_fossbot": true,
    "endpoint_id": "cd9f6b87ffae43f08cc70a24c7fd7482",
    "git_branch": "master",
    "git_url": "http://github.*******.git",
    "inc_config": {
      "action": "open",
      "event_type": "merge_request",
      "git_source_branch": "develop",
      "git_target_branch": "master",
      "merge_id": "12321",
      "parent_task_id": "4d8b52e071ce4f73bb552d27076f5e1a",
      "title": "New Test Cases"
    },
    "language": [
      {}
    ],
    "resource_pool_id": "cd9f6b87ffae43f08cc70a24c7fd7482",
    "rule_sets": [
      {
        "language": "cpp",
        "ruleset_id": "4d8b52e071ce4f73bb552d27076f5e1a"
      }
    ],
    "task_type": "full",
    "username": "test"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsCheck CreateTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  task_id
    string    Specifies the check task ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "task_id": "d161fd0**********cb3c1d6a783e"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "CC.00000000",
  "error_msg": "The network is busy. Please try again later."
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "CC.00000003",
  "error_msg": "The authentication information has expired."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
