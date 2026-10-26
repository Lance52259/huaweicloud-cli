# ListCodeSegments

This API is used to query code snippets.

- Service: SecMaster (SecMaster)
- API Version: v2
- Request: `GET /v2/{{project_id}}/workspaces/{{workspace_id}}/siem/code-segments`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace_id
    required    string    path    Workspace ID.
  --code_segment_id
    optional    string    query    Code snippet ID.
  --code_segment_name
    optional    string    query    Code snippet name.
  --limit
    optional    integer    query    **Definition**
    Data query limit.
    **Range**
    0-1000
    **Default Value**
    N/A
  --offset
    optional    integer    query    **Definition**
    Offset.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --sort_dir
    optional    string    query    Sorting order. The value can be **ASC** or **DESC**.
  --sort_key
    optional    string    query    Sorting by attribute.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SecMaster ListCodeSegments/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster ListCodeSegments/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  },
  "query": {
    "code_segment_id": "value",
    "code_segment_name": "value",
    "limit": 1,
    "offset": 1,
    "sort_dir": "value",
    "sort_key": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SecMaster ListCodeSegments/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Count.
  records.[N].code_segment_id
    string    UUID
  records.[N].project_id
    string    Project ID.
  records.[N].workspace_id
    string    Workspace ID.
  records.[N].code_segment_name
    string    Code snippet name.
  records.[N].description
    string    Code snippet description.
  records.[N].code
    string    Code snippet.
  records.[N].create_by
    string    IAM user ID.
  records.[N].create_time
    integer    Timestamp, in ms.
  records.[N].update_by
    string    IAM user ID.
  records.[N].update_time
    integer    Timestamp, in ms.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 2,
  "records": [
    {
      "code": "with\n  t1 as (\n    select\n      *,\n      appendInfo.login_ip as src_login_ip,\n      ipList as hostip1\n    from\n      s_sec_hss_alarm\n    where\n      appendInfo.event_type = 4004\n      and appendInfo.event_classid = 'login_0002'\n  ),\n  t2 as (\n    select\n      *\n    from\n      s_sec_hss_log\n    where\n      alarmKey = 'login_check_4'\n  ),\n  t3 as (\n    select\n      *,\n      hostName as resource_name,\n      ipList as hostip2\n    from\n      s_sec_hss_alarm\n    where\n      appendInfo.event_type = 1011\n  )\nselect\n  *\nfrom\n  t1,\n  t2,\n  t3\nwhere\n  t1.hostip1 = t2.appendInfo.login_ip\n  and t2.ipList = t3.hostip2",
      "code_segment_id": "28695ffb-629e-4d53-92db-9e978c9a0ca2",
      "code_segment_name": "111111",
      "create_by": "31a71935020041eca4e5126652f2623e",
      "create_time": 1725525663533,
      "description": "",
      "project_id": "c796dfc5f1644915ae072b7642a2cd93",
      "update_by": "31a71935020041eca4e5126652f2623e",
      "update_time": 1725525816221,
      "workspace_id": "5317af6c-aea0-4bd2-bd6b-08de5fd3b155"
    },
    {
      "code": "123",
      "code_segment_id": "5d40c243-dfa7-40f9-802c-5875a766b5eb",
      "code_segment_name": "\u003cimg src=1 onerror=alert(1)\u003e",
      "create_by": "97a32a8e599744d894c47c6fde4a239c",
      "create_time": 1728869586593,
      "description": "",
      "project_id": "c796dfc5f1644915ae072b7642a2cd93",
      "update_by": "97a32a8e599744d894c47c6fde4a239c",
      "update_time": 1728869607339,
      "workspace_id": "5317af6c-aea0-4bd2-bd6b-08de5fd3b155"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
