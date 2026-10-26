# ListResourceGroups

This API is used to query resource groups.

- Service: CES (CES)
- API Version: v2
- Request: `GET /v2/{{project_id}}/resource-groups`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --enterprise_project_id
    optional    string    query    **Definition**
    ID of the enterprise project.
    **Constraints**
    N/A
    **Range**
    The value contains 36 characters. It can only contain lowercase letters, digits, hyphens (-), and underscores (_). It can also be **0** (ID of the default enterprise project), or **all_granted_eps** (IDs of all enterprise projects).
    **Default Value**
    N/A
  --group_id
    optional    string    query    **Definition**
    Resource group ID.
    **Constraints**
    N/A
    **Range**
    The value starts with **rg** and is followed by 22 characters that can include letters and digits.
    **Default Value**
    N/A
  --group_name
    optional    string    query    **Definition**
    Resource group name. Fuzzy search is supported.
    **Constraints**
    N/A
    **Range**
    It allows 1 to 128 characters and can contain letters, digits, underscores (_), and hyphens (-).
    **Default Value**
    N/A
  --limit
    optional    integer    query    **Definition**
    Number of records on each page.
    **Constraints**
    N/A
    **Range**
    [1,100]
    **Default Value**
    100
  --offset
    optional    integer    query    **Definition**
    Pagination start value.
    **Constraints**
    N/A
    **Range**
    [0,10000]
    **Default Value**
    0
  --status
    optional    string    query    **Definition**
    Health status of a resource group.
    **Constraints**
    N/A
    **Range**
    - **health**: No alarms are generated.
    - **unhealthy**: An alarm is generated.
    - **no_alarm_rule**: No alarm rules have been set.
    **Default Value**
    N/A
  --type
    optional    string    query    **Definition**
    Method for adding resources to a resource group. If this parameter is not transferred, all resource group types are queried.
    **Constraints**
    N/A
    **Range**
    - **EPS**: by enterprise project.
    - **TAG**: by tag.
    - **Manual**: manual addition.
    - **COMB**: by multiple criteria.
    - **NAME**: by instance name.
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CES ListResourceGroups/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CES ListResourceGroups/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "group_id": "value",
    "group_name": "value",
    "limit": 1,
    "offset": 1,
    "status": "value",
    "type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CES ListResourceGroups/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    **Definition**
    Total number of resource groups.
    **Range**
    [0,1000]
  resource_groups.[N].group_name
    string    **Definition**
    Resource group name.
    **Range**
    The value allows 1 to 128 characters. It can only contain letters, digits, hyphens (-), and underscores (_).
  resource_groups.[N].group_id
    string    **Definition**
    Resource group ID.
    **Range**
    The value starts with **rg** and is followed by 22 characters that can include letters and digits.
  resource_groups.[N].create_time
    string    **Definition**
    Time when a resource group was created. The value is a UNIX timestamp in milliseconds. Example: **1603819753000**
  resource_groups.[N].update_time
    string    **Definition**
    Time when the resource group was modified. The value is a UNIX timestamp in milliseconds. Example: **1603819753000**
  resource_groups.[N].enterprise_project_id
    string    **Definition**
    ID of the enterprise project that a resource group belongs to.
    **Range**
    The value contains 36 characters. It can only contain lowercase letters, digits, and hyphens (-). It can be **0** (ID of the default enterprise project).
  resource_groups.[N].type
    string    **Definition**
    Method for adding resources to a resource group.
    **Range**
    - **EPS**: by enterprise project.
    - **TAG**: by tag.
    - **Manual**: manual addition.
    - **COMB**: by multiple criteria.
    - **NAME**: by instance name.
  resource_groups.[N].status
    string    **Definition**
    Metric monitoring status of the resource group.
    **Range**
    - **health**: No alarms are generated.
    - **unhealthy**: An alarm is generated.
    - **no_alarm_rule**: No alarm rules have been set.
  resource_groups.[N].event_status
    string    **Definition**
    Event monitoring status of the resource group.
    **Range**
    - **health**: No alarms are generated.
    - **unhealthy**: An alarm is generated.
    - **no_alarm_rule**: No alarm rules have been set.
  resource_groups.[N].resource_statistics.unhealthy
    integer    **Definition**
    Number of resources in the **Alarm** state in the resource group.
    **Range**
    [0,9999999]
  resource_groups.[N].resource_statistics.total
    integer    **Definition**
    Total number of resources in the resource group.
    **Range**
    [0,9999999]
  resource_groups.[N].resource_statistics.event_unhealthy
    integer    **Definition**
    Number of resources that have triggered alarms in the resource group.
    **Range**
    [0,9999999]
  resource_groups.[N].resource_statistics.namespaces
    integer    **Definition**
    Number of resource types in the resource group. For example, if ECS, EIP, and bandwidth are added to the resource group, the value is **2**.
    **Range**
    [0,9999999]
  resource_groups.[N].related_ep_ids.[N]
    array<string>    **Definition**
    Enterprise project ID.
    **Range**
    The value can contain letters, digits, and hyphens (-). It can be **0** (ID of the default enterprise project).
  resource_groups.[N].association_alarm_templates.[N].template_id
    string    **Definition**
    Alarm template ID.
    **Range**
    The value starts with **at** and allows 2 to 64 characters. It can contain only letters and digits.
  resource_groups.[N].association_alarm_templates.[N].template_name
    string    **Definition**
    Alarm template name.
    **Range**
    The value must start with a letter and allows 1 to 128 characters. It can contain only letters, digits, underscores (_), and hyphens (-).
  resource_groups.[N].resource_level
    string    **Definition**
    Resource level, which indicates the effective resource scope.
    **Range**
    - **product**: cloud product.
    - **dimension**: specific dimension.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 3,
  "resource_groups": [
    {
      "association_alarm_templates": [],
      "create_time": "2006-01-02T15:04:05.000Z",
      "enterprise_project_id": "0",
      "event_status": "no_alarm_rule",
      "group_id": "rg0123456789xxxx",
      "group_name": "group1",
      "related_ep_ids": [],
      "resource_level": "product",
      "resource_statistics": {
        "event_unhealthy": 0,
        "namespaces": 1,
        "total": 14,
        "unhealthy": 0
      },
      "status": "health",
      "type": "Manual",
      "update_time": "2006-01-02T15:04:05.000Z"
    },
    {
      "association_alarm_templates": [],
      "create_time": "2006-01-02T15:04:05.000Z",
      "enterprise_project_id": "d61d4705-5658-42f5-8e0c-70eb34d17b02",
      "event_status": "no_alarm_rule",
      "group_id": "rg0123456789xxxx",
      "group_name": "band",
      "related_ep_ids": [
        "0"
      ],
      "resource_level": "product",
      "resource_statistics": {
        "event_unhealthy": 0,
        "namespaces": 0,
        "total": 0,
        "unhealthy": 0
      },
      "status": "health",
      "type": "EPS",
      "update_time": "2006-01-02T15:04:05.000Z"
    },
    {
      "association_alarm_templates": [
        {
          "template_id": "at12321321",
          "template_name": "templatexxx"
        }
      ],
      "create_time": "2006-01-02T15:04:05.000Z",
      "enterprise_project_id": "0",
      "event_status": "no_alarm_rule",
      "group_id": "rg0123456789xxxx",
      "group_name": "group2",
      "related_ep_ids": [],
      "resource_level": "dimension",
      "resource_statistics": {
        "event_unhealthy": 0,
        "namespaces": 1,
        "total": 14,
        "unhealthy": 1
      },
      "status": "unhealthy",
      "type": "TAG",
      "update_time": "2006-01-02T15:04:05.000Z"
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "ces.0001",
  "error_msg": "the request format is invalid",
  "request_id": "txnEntry-DESKTOP-4LPFH08.txnId-466541d0-f1a6-429b-b747-98d4991671c1.ts-1637909316688.c-95"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "ces.0001",
  "error_msg": "the request format is invalid",
  "request_id": "txnEntry-DESKTOP-4LPFH08.txnId-466541d0-f1a6-429b-b747-98d4991671c1.ts-1637909316688.c-95"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "ces.0001",
  "error_msg": "the request format is invalid",
  "request_id": "txnEntry-DESKTOP-4LPFH08.txnId-466541d0-f1a6-429b-b747-98d4991671c1.ts-1637909316688.c-95"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "ces.0001",
  "error_msg": "the request format is invalid",
  "request_id": "txnEntry-DESKTOP-4LPFH08.txnId-466541d0-f1a6-429b-b747-98d4991671c1.ts-1637909316688.c-95"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
