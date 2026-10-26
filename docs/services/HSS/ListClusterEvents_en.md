# ListClusterEvents

This API is used to obtain alarm events in all clusters.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/cluster-protect/events`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    required    integer    query    **Definition**
    Number of records displayed on each page.
    **Constraints**
    Mandatory.
    **Range**
    Value range: 10 to 200
    **Default Value**
    10
  --offset
    required    integer    query    **Definition**
    Offset, which specifies the start position of the record to be returned.
    **Constraints**
    N/A
    **Range**
    The value range is 0 to 2,000,000.
    **Default Value**
    N/A
  --cluster_id
    optional    string    query    Specifies the cluster ID.
  --enterprise_project_id
    optional    string    query    **Definition**
    Enterprise project ID, which is used to filter assets in different enterprise projects. For details, see [Obtaining an Enterprise Project ID](hss_02_0027.xml).
    To query assets in all enterprise projects, set this parameter to **all_granted_eps**.
    **Constraints**
    You need to set this parameter only after the enterprise project function is enabled.
    **Range**
    The value can contain 1 to 256 characters.
    **Default Value**
    **0**: default enterprise project.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListClusterEvents --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListClusterEvents --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "cluster_id": "value",
    "enterprise_project_id": "value",
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListClusterEvents --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    **Definition**
    Total number.
    **Range**
    Minimum value: 0; maximum value: 10,000
  last_update_time
    integer    **Definition**
    Latest update time.
    **Range**
    The value range is 0 to 9,223,372,036,854,775,807.
  data_list.[N].action
    string    **Definition**
    Blocking action.
    **Range**
    The value can contain 1 to 32 characters.
  data_list.[N].cluster_name
    string    **Definition**
    Cluster name.
    **Range**
    The value can contain 1 to 64 characters.
  data_list.[N].cluster_id
    string    **Definition**
    Cluster ID.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].event_name
    string    **Definition**
    Event name.
    **Range**
    The value can contain 1 to 128 characters.
  data_list.[N].event_class_id
    string    **Definition**
    Unique event ID.
    **Range**
    The value can contain 1 to 128 characters.
  data_list.[N].event_id
    string    **Definition**
    Event ID.
    **Range**
    The value can contain 1 to 128 characters.
  data_list.[N].event_type
    integer    **Definition**
    Event type.
    **Range**
    Minimum value: 1,000; maximum value: 30,000
  data_list.[N].event_content
    string    **Definition**
    Event content.
    **Range**
    The value can contain 1 to 128 characters.
  data_list.[N].handle_status
    string    **Definition**
    Handling status.
    **Range**
    - **unhandled**
    - **handled**
  data_list.[N].create_time
    integer    **Definition**
    Creation time.
    **Range**
    The value range is 0 to 9,223,372,036,854,775,807.
  data_list.[N].update_time
    integer    **Definition**
    Update time.
    **Range**
    The value range is 0 to 9,223,372,036,854,775,807.
  data_list.[N].project_id
    string    **Definition**
    Project ID.
    **Range**
    The value can contain 1 to 128 characters.
  data_list.[N].enterprise_project_id
    string    **Definition**
    Enterprise ID.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].policy_name
    string    **Definition**
    Policy name.
    **Range**
    The value can contain 1 to 128 characters.
  data_list.[N].policy_id
    string    **Definition**
    Policy ID.
    **Range**
    The value can contain 1 to 128 characters.
  data_list.[N].resource_info.enforcement_action
    string    **Definition**
    Action.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].resource_info.group
    string    **Definition**
    Group.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].resource_info.message
    string    **Definition**
    Information.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].resource_info.name
    string    **Definition**
    Name.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].resource_info.namespace
    string    **Definition**
    Namespace.
    **Range**
    The value can contain 0 to 256 characters.
  data_list.[N].resource_info.version
    string    **Definition**
    Version.
    **Range**
    The value can contain 0 to 128 characters.
  data_list.[N].resource_info.kind
    string    **Definition**
    Resource type.
    **Range**
    The value can contain 1 to 64 characters.
  data_list.[N].resource_info.resource_name
    string    **Definition**
    Resource name.
    **Range**
    The value can contain 1 to 256 characters.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "action": "warn",
      "cluster_id": "44753d6c-415e-11ee-834b-0255ac1001b2",
      "cluster_name": "test",
      "create_time": 1695094500324,
      "enterprise_project_id": "0",
      "event_class_id": "clusterprotect_1001",
      "event_content": "{\"enforcementAction\":\"warn\",\"group\":\"\",\"kind\":\"Pod\",\"name\":\"deny11\",\"namespace\":\"test-lby\",\"version\":\"v1\"}",
      "event_id": "03368dc5-80ae-482f-8fa8-e62d778bb29f",
      "event_name": "test",
      "event_type": 3009,
      "handle_status": "unhandled",
      "policy_id": "4636a2d6-1b8c-44d3-863d-7d881348d32a",
      "policy_name": "lbytest-warn",
      "project_id": "84b5266c14ae489fa6549827f032dc62",
      "resource_info": {
        "enforcement_action": "warn",
        "group": "test",
        "kind": "Pod",
        "message": "hit label a4, vul image nginx can not startup.",
        "name": "deny11",
        "namespace": "test-lby",
        "resource_name": "test",
        "version": "v1"
      },
      "update_time": 1695094500324
    }
  ],
  "last_update_time": 1783648856102,
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
