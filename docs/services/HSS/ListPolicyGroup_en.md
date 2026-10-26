# ListPolicyGroup

This API is used to query the policy group list.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/policy/groups`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --container_mode
    optional    boolean    query    **Definition**
    Whether only the container edition policies are queried.
    **Constraints**
    N/A
    **Range**
    - **true**: Only the container edition policies are queried. Note: When the value of limit is 200, only the container policy group is returned.
    - **false**: All policies are queried. Note: When the value of limit is 200, only the premium policy group is returned.
    **Default Value**
    false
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
    optional    string    query    **Definition**
    Policy group ID.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 256 characters.
    **Default Value**
    N/A
  --group_name
    optional    string    query    **Definition**
    Policy group name.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 256 characters.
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

Run `hcloud HSS ListPolicyGroup --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListPolicyGroup --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "container_mode": true,
    "enterprise_project_id": "value",
    "group_id": "value",
    "group_name": "value",
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListPolicyGroup --cli-profile=profileName --cli-jsonInput=request.json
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
  data_list.[N].group_name
    string    **Definition**
    Policy group name.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].group_id
    string    **Definition**
    Policy group ID.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].description
    string    **Definition**
    Policy group description.
    **Range**
    The value can contain 0 to 64 characters.
  data_list.[N].host_num
    integer    **Definition**
    Associated servers.
    **Range**
    The value ranges from 0 to 1,000,000.
  data_list.[N].default_group
    boolean    **Definition**
    Whether a policy group is the default policy group.
    **Range**
    - **true**: The policy group is the default policy group.
    - **false**: The policy group is not the default policy group.
  data_list.[N].deletable
    boolean    **Definition**
    Whether the policy group can be deleted. The policy group can be deleted only if its **default_group** is **false** and **host_num** is **0**.
    **Range**
    - **true**: It can be deleted.
    - **false**: It cannot be deleted.
  data_list.[N].support_os
    string    **Definition**
    OS
    **Range**
    - **Linux**
    - **Windows**
  data_list.[N].support_version
    string    **Definition**
    Supported edition.
    **Range**
    - **hss.version.advanced**: professional edition
    - **hss.version.enterprise**: enterprise edition
    - **hss.version.premium**: premium edition
    - **hss.version.wtp**: WTP edition
    - **hss.version.container.enterprise**: container edition
  data_list.[N].protect_mode
    string    **Definition**
    Protection mode.
    **Range**
    - **high_detection**: sensitive mode
    - **equalization**: balanced mode
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "default_group": true,
      "deletable": false,
      "description": "container policy group for linux",
      "group_id": "c831f177-226d-4b91-be0f-bcf98d04ef5d",
      "group_name": "tenant_linux_container_default_policy_group ",
      "host_num": 0,
      "protect_mode": "equalization",
      "support_os": "Linux",
      "support_version": "hss.version.container.enterprise"
    },
    {
      "default_group": true,
      "deletable": false,
      "description": "enterprise policy group for windows",
      "group_id": "1ff54b90-1b3e-42a9-a1da-9883a83385ce",
      "group_name": "tenant_windows_enterprise_default_policy_group ",
      "host_num": 0,
      "protect_mode": "equalization",
      "support_os": "Windows",
      "support_version": "hss.version.enterprise"
    },
    {
      "default_group": true,
      "deletable": false,
      "description": "enterprise policy group for linux",
      "group_id": "1069bcc0-c806-4ccd-a35d-f1f7456805e9",
      "group_name": "tenant_linux_enterprise_default_policy_group ",
      "host_num": 1,
      "protect_mode": "equalization",
      "support_os": "Linux",
      "support_version": "hss.version.enterprise"
    },
    {
      "default_group": true,
      "deletable": false,
      "description": "premium policy group for windows",
      "group_id": "11216d24-9e91-4a05-9212-c4c1d646ee79",
      "group_name": "tenant_windows_premium_default_policy_group ",
      "host_num": 0,
      "protect_mode": "equalization",
      "support_os": "Windows",
      "support_version": "hss.version.premium"
    },
    {
      "default_group": true,
      "deletable": false,
      "description": "premium policy group for linux",
      "group_id": "e6e1228a-7bb4-424f-a42b-755162234da7",
      "group_name": "tenant_linux_premium_default_policy_group ",
      "host_num": 0,
      "protect_mode": "equalization",
      "support_os": "Linux",
      "support_version": "hss.version.premium"
    }
  ],
  "total_num": 5
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
