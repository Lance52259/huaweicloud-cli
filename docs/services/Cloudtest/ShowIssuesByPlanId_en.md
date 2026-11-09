# ShowIssuesByPlanId

Queries the requirement list in a test plan.

- Service: Cloudtest (Cloudtest)
- API Version: v1
- Request: `GET /v1/projects/{{project_id}}/plans/{{plan_id}}/issues`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --plan_id
    required    string    path    Test plan ID, which uniquely identifies a test plan. The value is a string of 11 to 34 characters.
  --limit
    required    integer    query    Number of items displayed on each page. A maximum of 200 items are supported.
  --offset
    required    integer    query    Offset, which is the position where the query starts. The value must be greater than or equal to 0.
```

## Examples

```bash
hcloud Cloudtest ShowIssuesByPlanId --cli-profile=profileName --project_id=value --plan_id=value --limit=1 --offset=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  [N].end_date
    string    Deadline
  [N].iteration.id
    string    Object ID
  [N].iteration.name
    string    object name
  [N].module.id
    string    Object ID
  [N].module.name
    string    object name
  [N].name
    string    Work item name
  [N].owner.id
    string    Object ID
  [N].owner.name
    string    object name
  [N].parent_issue
    string    Parent work item
  [N].plan_id
    string    Test plan ID
  [N].project_id
    string    DevCloud project ID, which uniquely identifies a project. The value contains 32 characters.
  [N].region_id
    string    Region
  [N].severity.id
    string    Object ID
  [N].severity.name
    string    object name
  [N].start_date
    string    Start date
  [N].status.id
    string    Object ID
  [N].status.name
    string    object name
  [N].tracker.id
    string    Object ID
  [N].tracker.name
    string    object name
  [N].workitem_id
    string    Work item ID
```

## Output Examples

### Successful response example (HTTP 201)

```json
"[\n  {\n    \"end_date\": \"2021-12-11 00:00:00\",\n    \"iteration\": {\n      \"id\": \"ID\",\n      \"name\": \"Name\"\n    },\n    \"module\": {\n      \"id\": \"ID\",\n      \"name\": \"Name\"\n    },\n    \"name\": \"Work item 1\",\n    \"owner\": {\n      \"id\": \"ID\",\n      \"name\": \"Name\"\n    },\n    \"parent_issue\": \"4192352\",\n    \"plan_id\": \"c7c2ddf2ea914164ac6ee76bf11a30ea\",\n    \"project_id\": \"9b26f58ec29943f681804a6628779a23\",\n    \"region_id\": \"cn-north-7\",\n    \"severity\": {\n      \"id\": \"ID\",\n      \"name\": \"Name\"\n    },\n    \"start_date\": \"2021-12-10 00:00:00\",\n    \"status\": {\n      \"id\": \"ID\",\n      \"name\": \"Name\"\n    },\n    \"tracker\": {\n      \"id\": \"ID\",\n      \"name\": \"Name\"\n    },\n    \"workitem_id\": \"4192353\"\n  }\n]"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
