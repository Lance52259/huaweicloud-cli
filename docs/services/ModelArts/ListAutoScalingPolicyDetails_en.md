# ListAutoScalingPolicyDetails

This interface is used to query the list of automatic scaling policies.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `GET /v1/{{project_id}}/services/{{service_id}}/models/{{model_id}}/auto-scaling-policies`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --model_id
    required    string    path    Model ID.
  --service_id
    required    string    path    Service ID.
  --limit
    optional    integer    query    Specifies the maximum number of entries returned per page. The default value is 1000.
  --offset
    optional    integer    query    Start page of the pagination list. The default value is 0.
  --order
    optional    string    query    Sorting mode. The options are as follows:
    - asc: sort in ascending order.
    - desc: indicates the descending order. The default value is used.
  --policy_name
    optional    string    query    Specifies the name of the automatic scaling policy. By default, the policy name is not filtered.
  --policy_type
    optional    string    query    Specifies the type of the automatic scaling policy. The options are as follows:
    - cron: scheduled scaling policy
  --sort_by
    optional    string    query    Specifies the sorting field. The options are as follows:
    - created_at: indicates the time when the automatic scaling policy is created. The default value is used.
    - policy_name: specifies the policy name.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ModelArts ListAutoScalingPolicyDetails --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ModelArts ListAutoScalingPolicyDetails --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "model_id": "value",
    "project_id": "value",
    "service_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "order": "value",
    "policy_name": "value",
    "policy_type": "value",
    "sort_by": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ModelArts ListAutoScalingPolicyDetails --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_count
    integer    Indicates the total number of automatic scaling policies that meet the search criteria when pagination is not enabled.
  count
    integer    Indicates the total number of automatic scaling policies in the query result list in pagination mode.
  policies.[N].workspace_id
    string    Workspace ID. The default value is 0, indicating the default workspace.
  policies.[N].policy_name
    string    Specifies the name of the automatic scaling policy.
  policies.[N].policy_id
    string    Specifies the ID of an automatic scaling policy.
  policies.[N].policy_type
    string    Specifies the automatic scaling policy type. Currently, the parameter value can only be cron, indicating the scheduled scaling policy.
  policies.[N].created_at
    string    Update time. The format is YYYY-MM-DDThh:mm:ss UTC time.
  policies.[N].updated_at
    string    Update time, in YYYY-MM-DDThh:mm:ss (UTC) format.
  policies.[N].rules.[N].rule_name
    string    Specifies the name of an automatic scaling rule.
  policies.[N].rules.[N].schedule
    string    Indicates the running time and period of a task in a scheduled auto scaling policy.
  policies.[N].rules.[N].target_replicas
    integer    Specifies the number of instances to be automatically scaled in or out.
  policies.[N].rules.[N].disable
    boolean    Indicates whether a rule is disabled. The options are as follows:
    - true: The rule is disabled.
    - false: The rule is enabled.
  policies.[N].rules.[N].status
    string    Latest status of a rule. The options are as follows:
    - creating: The rule is being created.
    - creation-succeed: The rule is successfully created.
    - creation-failed: The rule fails to be created.
    - trigger-succeed: The rule is successfully triggered.
    - trigger-failed: The rule fails to be triggered.
  policies.[N].rules.[N].trigger_time
    string    Last time the rule was triggered.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 1,
  "policies": [
    {
      "created_at": "2024-01-01T00:00:00Z,",
      "policy_id": "a9c8efe54f584caaa087725895a746b5",
      "policy_name": "autoscalingtest001",
      "policy_type": "cron",
      "rules": [
        {
          "disable": false,
          "rule_name": "autoscalingrule001",
          "schedule": "0 0 * * *",
          "status": "trigger-succeed",
          "target_replicas": 2,
          "trigger_time": "2024-01-02T00:00:00"
        }
      ],
      "updated_at": "2024-01-01T00:00:00Z,",
      "workspace_id": 0
    }
  ],
  "total_count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
