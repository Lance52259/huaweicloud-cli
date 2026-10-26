# ListHostGroups

This API is used to query server groups.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/host-management/groups`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --region
    optional    string    header    **Definition**
    Region ID, which is used to query assets in the required region. For details about how to obtain a region ID, see [Obtaining a Region ID](hss_02_0026.xml).
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 128 characters.
    **Default Value**
    N/A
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
  --group_name
    optional    string    query    **Definition**
    Server group name.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 64 characters.
    **Default Value**
    N/A
  --limit
    optional    integer    query    **Definition**
    Number of records displayed on each page.
    **Constraints**
    N/A
    **Range**
    Value range: 10-200
    **Default Value**
    10
  --offset
    optional    integer    query    **Definition**
    Offset, which specifies the start position of the record to be returned.
    **Constraints**
    N/A
    **Range**
    The value range is 0 to 2,000,000.
    **Default Value**
    The default value is **0**.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListHostGroups --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListHostGroups --skeleton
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
    "group_name": "value",
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListHostGroups --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    **Definition**
    Total number.
    **Range**
    The value range is 0 to 2,147,483,647.
  data_list.[N].group_id
    string    **Definition**
    Unique ID of the server group that the server belongs to.
    **Range**
    The value can contain 0 to 64 characters.
  data_list.[N].group_name
    string    **Definition**
    Server group name.
    **Range**
    The value can contain 0 to 256 characters.
  data_list.[N].host_num
    integer    **Definition**
    Number of affected servers.
    **Range**
    The value range is 0 to 2,147,483,647.
  data_list.[N].risk_host_num
    integer    **Definition**
    Unsafe servers.
    **Range**
    0 to 2,147,483,647
  data_list.[N].unprotect_host_num
    integer    **Definition**
    Number of unprotected servers.
    **Range**
    0 to 2,147,483,647
  data_list.[N].host_id_list.[N]
    array<string>    **Definition**
    Server ID list.
    **Range**
    N/A
  data_list.[N].is_outside
    boolean    **Definition**
    Whether a server group is an on-premises data center server group.
    **Range**
    **true** or **false**
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "group_id": "fcf8097f-2b6e-3eab-89cb-62d125ad6417",
      "group_name": "test",
      "host_id_list": [
        "xxx"
      ],
      "host_num": 0,
      "is_outside": true,
      "risk_host_num": 0,
      "unprotect_host_num": 0
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
