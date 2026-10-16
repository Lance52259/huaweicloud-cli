# ListStatusStatistic

Query the statistics of work item status in an iteration (by handler).

- Service: ProjectMan (ProjectMan)
- API Version: v4
- Request: `GET /v4/projects/{{project_id}}/status-statistic`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --iteration_id
    required    integer    query    Iteration ID
  --status_id
    required    integer    query    Status ID
  --tracker_id
    required    integer    query    Work item type ID. 1: requirement; 2: task/task; 3: defect /Bug,5Epic,6Feature,7Story
```

## Examples

```bash
hcloud ProjectMan ListStatusStatistic --cli-profile=profileName --project_id=value --iteration_id=1 --status_id=1 --tracker_id=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  [N].user.user_id
    string    User UUID
  [N].user.user_num_id
    integer    User Digital ID
  [N].user.id
    integer    Specifies the user ID.
  [N].user.name
    string    User Name
  [N].user.nick_name
    string    Nickname
  [N].item_count
    integer    Total number of work items that meet the criteria
  [N].data.{*}
    integer    Statistics on the status of a work item.
```

## Output Examples

### Successful response example (HTTP 200)

```json
"[\n    {\n        \"user\": {\n            \"user_id\": \"112a642015cf11eca152fa163ec9f6c1\",\n            \"user_num_id\": 5055,\n            \"name\": \"devcloud_devcloud_test_01_05\"\n        },\n        \"item_count\": 1,\n        \"data\": {\n            \"5874579\": 1\n        }\n    },\n    {\n        \"user\": {\n            \"user_id\": \"1139ffb615cf11eca152fa163ec9f6c1\",\n            \"user_num_id\": 5255,\n            \"name\": \"devcloud_devcloud_test_01_test\"\n        },\n        \"item_count\": 1,\n        \"data\": {\n            \"5874580\": 1\n        }\n    },\n    {\n        \"user\": {\n            \"user_id\": \"a360371833bf4c558f796fd707b44daf\",\n            \"user_num_id\": 9078,\n            \"nick_name\": \"sstest5\",\n            \"name\": \"devcloud_devcloud_test_01\"\n        },\n        \"item_count\": 2,\n        \"data\": {\n            \"5874581\": 1,\n            \"5874584\": 1\n        }\n    },\n    {\n        \"user\": {\n            \"user_id\": \"D0XCOQMxQ9Nujj9lybk51lFEQzpdpzMc\",\n            \"user_num_id\": 15437,\n            \"name\": \"devcloud_devcloud_test_01_FederationUser\"\n        },\n        \"item_count\": 1,\n        \"data\": {\n            \"5874582\": 2\n        }\n    }\n]"
```
### Error response example (HTTP 400)

```json
{
  "error_code": "PM.00000001",
  "error_msg": "Parameter error."
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "DEV.00000003",
  "error_msg": "The authentication information has expired."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
