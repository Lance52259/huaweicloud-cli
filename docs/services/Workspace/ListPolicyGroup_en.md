# ListPolicyGroup

Queries brief information of a policy group, excluding policy information and application object information.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/policy-groups`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --description
    optional    string    query    Policy group description.
  --is_group_name_accurate
    optional    boolean    query    Exact query by policy group name.
  --limit
    optional    integer    query    Limits the quantity of returned policy groups in pagination query. If this parameter is not specified, all policy groups that meet the search criteria are returned. The value ranges from 0 to 100.
  --offset
    optional    integer    query    Where the pagination query starts. The value ranges from 0 to 1,000.
  --policy_group_id
    optional    string    query    Filters results by policy group ID.
  --policy_group_name
    optional    string    query    Filters results by policy group name.
  --priority
    optional    integer    query    Filters results by priority. The value cannot exceed the maximum value of the existing policy group's priority.
  --update_time
    optional    string    query    Filters results by update time. The time format is yyyy-MM-dd HH:mm:ss.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace ListPolicyGroup --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ListPolicyGroup --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "description": "value",
    "is_group_name_accurate": true,
    "limit": 1,
    "offset": 1,
    "policy_group_id": "value",
    "policy_group_name": "value",
    "priority": 1,
    "update_time": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace ListPolicyGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  policy_groups.[N].policy_group_id
    string    Policy group ID.
  policy_groups.[N].policy_group_name
    string    Policy group name.
  policy_groups.[N].priority
    integer    Priority.
  policy_groups.[N].update_time
    string    Update date.
  policy_groups.[N].description
    string    Policy group description.
  total_count
    integer    Total quantity.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "policy_groups": [
    {
      "description": "Policy group description 1.",
      "policy_group_id": "8ac225c2781f230a01781f29b2e7xxxx",
      "policy_group_name": "Policy group 1",
      "priority": 1,
      "update_time": "2021-03-12 12:02:01"
    },
    {
      "description": "Policy group description 2.",
      "policy_group_id": "8ac225c2781edb0d01781edde3f4xxxx",
      "policy_group_name": "Policy group 2",
      "priority": 2,
      "update_time": "2021-03-12 09:06:44"
    }
  ],
  "total_count": 2
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
