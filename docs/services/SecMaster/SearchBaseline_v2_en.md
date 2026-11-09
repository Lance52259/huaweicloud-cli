# SearchBaseline

This API is used to query the list of baseline inspection results.

- Service: SecMaster (SecMaster)
- API Version: v2
- Request: `POST /v2/{{project_id}}/workspaces/{{workspace_id}}/sa/baseline/search`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    required    string    header    **Definition**
    Language. Reference value: **zh-cn** or **en-us**.
    **Constraints**
    N/A
    **Range**
    **zh-cn**: Chinese environment
    **en-us**: English environment
    **Default Value**
    N/A
  --workspace_id
    required    string    path    **Definition**
    Workspace ID.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --condition.conditions.[N].data.[N]
    optional    array<string>    body    Expression content.
  --condition.conditions.[N].name
    optional    string    body    Expression name.
  --condition.logics.[N]
    optional    array<string>    body    Expression name.
  --from_date
    optional    string    body    Start time. The format is ISO 8601: YYYY-MM-DDTHH:mm:ss.ms+Time zone. Time zone refers to where the incident occurred. If this parameter cannot be parsed, the default time zone GMT+8 is used.
  --limit
    optional    integer    body    The number of records on each page.
  --offset
    optional    integer    body    Offset. The records after this offset will be queried.
  --order
    optional    string    body    "DESC": Descending order; **ASC**: Ascending order.
  --sort_by
    optional    string    body    Sorting keyword.
  --to_date
    optional    string    body    End time. The format is ISO 8601: YYYY-MM-DDTHH:mm:ss.ms+Time zone. Time zone refers to where the incident occurred. If this parameter cannot be parsed, the default time zone GMT+8 is used.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SecMaster SearchBaseline/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster SearchBaseline/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "condition": {
      "conditions": [
        {
          "data": [
            {}
          ],
          "name": "title"
        }
      ],
      "logics": [
        {}
      ]
    },
    "from_date": "2024-01-03T19:28:52.023+08:00",
    "limit": 10,
    "offset": 0,
    "order": "DESC",
    "sort_by": "last_observed_time",
    "to_date": "2024-01-03T19:28:52.023+08:00"
  },
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SecMaster SearchBaseline/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  code
    string    Error code.
  total
    integer    Total number of queried results.
  size
    integer    The number of records on each page.
  page
    integer    Offset.
  success
    boolean    Successful or not.
  data.[N]
    array<object>    Query result list.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "code": "00000000",
  "data": [
    {
      "create_time": "2024-01-03T01:16:21.666+08:00",
      "data_object": {
        "arrive_time": "2024-01-03T11:28:03.993Z+0800",
        "baseline_type": {
          "baseline_type": "Compliance Check",
          "baseline_type_en": "Compliance Check",
          "baseline_type_zh": "Compliance Check",
          "category": "",
          "category_en": "",
          "category_zh": "",
          "id": "23f48a58cXXX162846076cd0"
        },
        "catalog_id": "9378d1e8-XXX-4aae-XXX-c41cf6829ede",
        "checkitem_id": "13fcc967-cb49-XXX-811a-9f72ce6ce8ac",
        "compliance_package_id": "39488f96-XXX-4cc6-XXX-ad3c29b3a6c2",
        "create_time": "2024-01-02T17:16:21.666Z+0800",
        "data_source": {
          "company_name": "xxx",
          "domain_id": "ac7438b990efXXXb45e8bf4",
          "product_feature": "SA",
          "product_module": "Base-line",
          "product_name": "SecMaster",
          "project_id": "15645222e8XXX93dab6341da6",
          "region_id": "xxx",
          "source_type": 1
        },
        "dataclass_id": "f846c8e0-XXX-XXX-bcbf-f77190847f08",
        "domain_id": "ac7438b990eXXX1004eb45e8bf4",
        "domain_name": "ac7438b99XXX1004eb45e8bf4",
        "end_time": "2024-01-03T11:28:51.564Z+0800",
        "execitem_id": "ca2a1361-5738-479c-8c40-d078e775a23a",
        "execitem_version": 1,
        "first_observed_time": "2024-01-03T11:28:50.955Z+0800",
        "handle_status": "qualified",
        "id": "39c56d70a9c2492XXXd91934cb5cb_13fcc967-XXX-494b-XXX-9f72ce6ce8ac",
        "is_deleted": false,
        "last_observed_time": "2024-01-03T11:28:51.564Z+0800",
        "method": 1,
        "origin_id": "",
        "project_id": "15645222e874XXX93dab6341da6",
        "region_id": "xxx",
        "region_name": "xxx",
        "resource": {
          "domain_id": "ac7438b990eXXX04eb45e8bf4",
          "id": "39c56d70a9cXXX1934cb5cb",
          "name": "adfasd",
          "project_id": "15645222XXXc93dab6341da6",
          "provider": "xxx",
          "region_id": "xxx",
          "type": "agency"
        },
        "severity": "informational",
        "start_time": "2024-01-03T11:28:50.955Z+0800",
        "task_id": "10da8403-XXX-442d-XXX-fa2fdf42a3a1",
        "title": "Checking Agency Permissions for Project-Level Services",
        "trigger_flag": false,
        "update_time": "2024-01-03T11:28:51.887Z+0800",
        "workspace_id": "1350a050-XXX-45e2-XXX-9cbfef116de7"
      },
      "dataclass_ref": {
        "id": "f846c8e0-XXX-3767-XXX-f77190847f08"
      },
      "format_version": 0,
      "id": "39c56d7XXX278fXXX934cb5cb_13fcc967-cb49-XXX-811a-9f72ce6ce8ac",
      "update_time": "2024-01-03T19:28:51.887+08:00",
      "version": 0
    },
    {
      "create_time": "2024-01-03T01:16:21.821+08:00",
      "data_object": {
        "arrive_time": "2024-01-03T11:28:03.993Z+0800",
        "baseline_type": {
          "baseline_type": "Compliance Check",
          "baseline_type_en": "Compliance Check",
          "baseline_type_zh": "Compliance Check",
          "category": "",
          "category_en": "",
          "category_zh": "",
          "id": "23f48a58c5b2fXXX162846076cd0"
        },
        "catalog_id": "9378d1e8-XXX-4aae-XXX-c41cf6829ede",
        "checkitem_id": "13fcc967-cb49-XXX-811a-9f72ce6ce8ac",
        "compliance_package_id": "39488f96-XXX-4cc6-XXX-ad3c29b3a6c2",
        "create_time": "2024-01-02T17:16:21.821Z+0800",
        "data_source": {
          "company_name": "xxx",
          "domain_id": "ac7438b990efXXX004eb45e8bf4",
          "product_feature": "SA",
          "product_module": "Base-line",
          "product_name": "SecMaster",
          "project_id": "15645222XXX5c93dab6341da6",
          "region_id": "xxx",
          "source_type": 1
        },
        "dataclass_id": "f846c8e0-XXX-3767-bcbf-f77190847f08",
        "domain_id": "ac7438b990eXXXb741004eb45e8bf4",
        "domain_name": "ac7438bXXX37b741004eb45e8bf4",
        "end_time": "2024-01-03T11:28:51.701Z+0800",
        "execitem_id": "ca2a1361-XXX-479c-XXX-d078e775a23a",
        "execitem_version": 1,
        "first_observed_time": "2024-01-03T11:28:51.565Z+0800",
        "handle_status": "qualified",
        "id": "f295575ab57XXX977d9be93ca9fe_13fcc967-XXX-494b-XXX-9f72ce6ce8ac",
        "is_deleted": false,
        "last_observed_time": "2024-01-03T11:28:51.701Z+0800",
        "method": 1,
        "origin_id": "",
        "project_id": "15645222e8XXXa985c93dab6341da6",
        "region_id": "xxx",
        "region_name": "xxx",
        "resource": {
          "domain_id": "ac7438b99XXX1004eb45e8bf4",
          "id": "f295575ab57bXXXd9be93ca9fe",
          "name": "apigw_admin_trust_secmaster",
          "project_id": "15645222e8XXX93dab6341da6",
          "provider": "xxx",
          "region_id": "xxx",
          "type": "agency"
        },
        "severity": "informational",
        "start_time": "2024-01-03T11:28:51.565Z+0800",
        "task_id": "10da8403-4955XXXd-a974-faXXX2a3a1",
        "title": "Entrusted Permission Configuration Check in Project Services",
        "trigger_flag": false,
        "update_time": "2024-01-03T11:28:52.023Z+0800",
        "workspace_id": "1350a050-d09a-4XXX-9503-9cbfef116de7"
      },
      "dataclass_ref": {
        "id": "f846c8e0-cf0e-XXX-bcbf-XXX7f08"
      },
      "format_version": 0,
      "id": "f295575ab57b49XXXe93ca9fe_13fcc967-XXX-494b-XXX-9f72ce6ce8ac",
      "update_time": "2024-01-03T19:28:52.023+08:00",
      "version": 0
    }
  ],
  "page": 0,
  "size": 10,
  "success": true,
  "total": 2
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "SecMaster.00040006",
  "error_msg": "Invalid request parameters"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "SecMaster.90010015",
  "error_msg": "Unauthorized request"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "SecMaster.00040011",
  "error_msg": "Internal system error."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
