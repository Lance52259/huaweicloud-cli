# ModifyDecoyPortPolicy

This API is used to edit a dynamic port honeypot policy.

- Service: HSS (HSS)
- API Version: v5
- Request: `PUT /v5/{{project_id}}/honeypot-port/policy/{{policy_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --policy_id
    required    string    path    **Definition**
    Policy ID.
    **Constraints**
    Mandatory.
    **Range**
    The value can contain 1 to 64 characters.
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
  --host_id.[N]
    required    array<string>    body    Server list
  --os_type
    required    string    body    **Definition**
    OS Type
    **Range**
    - **Linux**
    - **Windows**
  --policy_name
    required    string    body    Policy name
  --ports_list.[N].port
    required    integer    body    Port
  --ports_list.[N].protocol
    required    string    body    Protocol type. The value can be:
    - "tcp"
    - "tcp6"
  --white_ip.[N]
    required    array<string>    body    IP addresses
  --group_list.[N]
    optional    array<string>    body    Group list
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ModifyDecoyPortPolicy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ModifyDecoyPortPolicy --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "group_list": [
      {}
    ],
    "host_id": [
      {}
    ],
    "os_type": "value",
    "policy_name": "value",
    "ports_list": [
      {
        "port": 1,
        "protocol": "value"
      }
    ],
    "white_ip": [
      {}
    ]
  },
  "path": {
    "policy_id": "value",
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
hcloud HSS ModifyDecoyPortPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
