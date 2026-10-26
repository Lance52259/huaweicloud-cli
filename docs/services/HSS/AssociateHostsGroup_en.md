# AssociateHostsGroup

This API is used to assign objects to groups.

- Service: HSS (HSS)
- API Version: v5
- Request: `POST /v5/{{project_id}}/host-management/group/associate`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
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
  --group_id
    required    string    body    **Definition**
    Server group ID.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 128 characters.
    **Default Value**
    N/A
  --operate_all
    required    boolean    body    **Definition**
    Whether to allocate all servers to the group. If the value is **true**, all servers are allocated to the group, and you do not need to specify **host_id_list**. If the value is **false**, you need to specify **host_id_list**.
    **Constraints**
    N/A
    **Range**
    - **true**: All servers are allocated to the group, and you do not need to specify **host_id_list**.
    - **false**: Only the specified servers are allocated to the group. In this case, you need to specify **host_id_list**.
    **Default Value**
    N/A
  --host_id_list.[N]
    optional    array<string>    body    **Definition**
    Server ID list.
    **Constraints**
    N/A
    **Range**
    The list length ranges from 1 to 200 records.
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS AssociateHostsGroup --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS AssociateHostsGroup --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "group_id": "value",
    "host_id_list": [
      {}
    ],
    "operate_all": true
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS AssociateHostsGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
