# ListProtectionServers

This API is used to query the protected server list. It queries the protected server data, including the server name, IP address, operating system, server group name, protection policy, protection status, microservice protection status, RASP protection status, and number of attacks prevented by RASP.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/rasp/servers`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --app_status
    required    string    query    Application protection status. The options are as follows:
      - closed: protection disabled
      - opened: protection enabled
  --limit
    required    integer    query    Number of records displayed on each page.
  --offset
    required    integer    query    Start time of the query.
  --app_type
    optional    string    query    Application type. The value can be:
      - java: Java application protection.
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
  --host_ip
    optional    string    query    Server private IP address
  --host_name
    optional    string    query    Server name
  --os_type
    optional    string    query    OS type. Its value can be:
     - Linux
     - Windows
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListProtectionServers --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListProtectionServers --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "app_status": "value",
    "app_type": "value",
    "enterprise_project_id": "value",
    "host_ip": "value",
    "host_name": "value",
    "limit": 1,
    "offset": 1,
    "os_type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListProtectionServers --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    Total
  data_list.[N].host_id
    string    Server ID
  data_list.[N].agent_id
    string    Agent ID
  data_list.[N].agent_version
    string    Agent version
  data_list.[N].host_name
    string    Server name
  data_list.[N].public_ip
    string    EIP
  data_list.[N].private_ip
    string    Private IP address.
  data_list.[N].os_type
    string    **Definition**
    OS supported by the policy.
    **Constraints**
    N/A
    **Range**
    Its value can be:
      - **Windows**
      - **Linux**
    **Default Value**
    N/A
  data_list.[N].rasp_status
    string    **Definition**
    Application protection status.
    **Constraints**
    N/A
    **Range**
    The options are as follows:
    - **app_install_processing**: The protection is being enabled.
    - **app_protected**: The protection is successful.
    - **app_install_failed**: Protection failed (installation failed).
    - **app_not_configure**: not protected
    - **app_partially_protected**: partially protected
    - **app_all_failed**: Protection failed.
    - **app_uninstall_processing**: uninstalling
    **Default Value**
    N/A
  data_list.[N].policy_name
    string    Protection policy name
  data_list.[N].is_friendly_user
    boolean    Whether the user is a friendly user
  data_list.[N].agent_support_auto_attach
    boolean    Whether the agent supports dynamic loading
  data_list.[N].agent_status
    string    **Definition**
    Agent status.
    **Constraints**
    N/A
    **Range**
    The options are as follows:
    - **installed**
    - **not_installed**
    - **online**
    - **offline**
    - **install_failed**
    - **installing**
    **Default Value**
    N/A
  data_list.[N].auto_attach
    boolean    Whether the dynamic loading is enabled.
  data_list.[N].protect_status
    string    Protection status. | - Agent protection status. The options are as follows:   - **closed**   - **opened**
  data_list.[N].group_id
    string    Server group ID
  data_list.[N].group_name
    string    Server group name
  data_list.[N].protect_event_num
    integer    Number of protection events
  data_list.[N].rasp_port
    integer    RASP port number
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "agent_id": "06af36ee0874501a2***********bb908fb818a8fdf2e0af487457ebc22",
      "agent_support_auto_attach": true,
      "agent_version": "3.2.17",
      "auto_attach": false,
      "group_id": "d9327506-5282-3017-9077-******",
      "host_id": "d04e7903-0a66-4fde-93e7-*******",
      "host_name": "ecs-******-nacos-test",
      "is_friendly_user": true,
      "os_type": "Linux",
      "policy_name": "Default policy",
      "private_ip": "192.168.0.**",
      "protect_event_num": 0,
      "protect_status": "opened",
      "public_ip": "",
      "rasp_port": 19999,
      "rasp_status": "app_not_configure"
    }
  ],
  "total_num": 9
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
