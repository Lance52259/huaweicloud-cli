# ListEp

Query the enterprise project list.

call the sample for curl:
```
curl -v -H "Content-Type:application/json" -H "x-auth-token: ******" -X GET "https://ip:port/v1.0/enterprise-projects"
```

|SLA Item|Definition|
|Request success rate| >= 99.9%|
|Availability|Tier1|
|Data consistency|They are finally consistent. Inconsistency duration is less than 1 minute.|
|Throughput|600 times/minute|
|Throughput|30 times/second|
|TP50 request latency|1500 ms|
|TP99.9 request latency|3000 ms|


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /v1.0/enterprise-projects`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --x-region-from
    optional    string    header    Token type. The value is regionId. This parameter is mandatory for a token whose Scope is project, for example, cn-north-1.
  --auth_action
    optional    string    query    Enterprise projects on which you have specified action permissions. Separate the names of multiple enterprise projects with commas (,). A maximum of 10 action permission are supported. This parameter is available only when query_type is set to auth.
  --contain_default
    optional    boolean    query    Whether the default enterprise project is included. The statistics page on the administrator portal does not count the default enterprise project.
  --contain_not_authorize
    optional    boolean    query    Controls whether the enterprise project list includes the enterprise projects that cannot be authorized..
  --domain_id
    optional    string    query    Tenant ID. This parameter is mandatory for the op_service permission.
  --federation
    optional    string    query    Query enterprise projects which has enabled cloud federation or not.
  --federation_system
    optional    string    query    Query enterprise projects which has cloud federation with the system of HWS, HCSO or CTC.
  --id
    optional    string    query    Enterprise project ID. Value 0 indicates that the default enterprise project is queried.
  --ids
    optional    string    query    List of enterprise project IDs, separated by commas (,). Up to 100 enterprise project IDs are supported.
  --inherit
    optional    boolean    query    Whether to query enterprise projects in lower-level VDCs. This parameter is valid only when the VDC_ID parameter has been set.
  --limit
    optional    string    query    The number of records to be queried, which ranges from 1 to 1000. The default value is 1000.
  --name
    optional    string    query    Enterprise project name. Fuzzy matching is supported.
  --offset
    optional    string    query    Index position, which starts from the next data record specified by offset. The value must be a number and cannot be a negative number. The default value is 0. The maximum value of offset is 1000000000.
  --project_id
    optional    string    query    Resource set ID, used to query the enterprise project list in a specified resource space.
  --query_type
    optional    string    query    Query type. The value can be auth, auths, or list. The default value is auth. Value auth indicates that the enterprise projects on which the user has permissions are queried. Value auths indicates that all enterprise projects on which the user has permissions are queried. Value list indicates that all enterprise projects are queried.
  --quota_unit_id
    optional    string    query    quota unit id.
  --sort_dir
    optional    string    query    Sorting direction. The value can be asc or desc. The default value is desc.
  --sort_key
    optional    string    query    Sorting field. The value can be created_at, updated_at or name. The default value is created_at.
  --status
    optional    integer    query    Enterprise project status. The value can be 1 or 2. 1 indicates that the enterprise project is enabled, and 2 indicates that the enterprise project is disabled. Currently, a enterprise project cannot be disabled. The default value is 1.
  --type
    optional    string    query    Enterprise project type. The value can be prod or poc. Currently, the poc type is not supported. The default value is prod.
  --vdc_id
    optional    string    query    VDC ID, used to query the enterprise project list in a specified VDC. This parameter can only be used by users who have the permission to manage enterprise projects.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS ListEp --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ListEp --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "auth_action": "value",
    "contain_default": true,
    "contain_not_authorize": true,
    "domain_id": "value",
    "federation": "value",
    "federation_system": "value",
    "id": "value",
    "ids": "value",
    "inherit": true,
    "limit": "value",
    "name": "value",
    "offset": "value",
    "project_id": "value",
    "query_type": "value",
    "quota_unit_id": "value",
    "sort_dir": "value",
    "sort_key": "value",
    "status": 1,
    "type": "value",
    "vdc_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS ListEp --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 201)

```json
{
  "enterprise_projects": [
    {
      "created_at": "2018-05-18T06:49:06Z",
      "delete_flag": true,
      "description": "hello world!",
      "domain_id": "domainId",
      "domain_name": "xxx",
      "eps_federations": [
        "-1062080391",
        "417050500"
      ],
      "hcs_federation": false,
      "id": "6fbcf2f3-3164-4d32-9a3e-a8886dc38c24",
      "name": "auto_test",
      "project_federation": false,
      "project_id": "projectId",
      "project_name": "xxx",
      "quota_unit_type": "default",
      "remote_status": [
        {
          "account_id": "xx",
          "eps_status": true,
          "remote_eps_id": "xx"
        }
      ],
      "status": 1,
      "type": "prod",
      "updated_at": "2018-05-28T02:21:36Z",
      "vdc_federation": true,
      "vdc_id": "vdcId",
      "vdc_name": "xxx"
    }
  ],
  "total_count": 1
}
```

## Common Error Codes

No built-in error code data for this service.
