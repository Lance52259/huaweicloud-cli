# ShowDecoyPortPolicyDetails

This API is used to view dynamic port honeypot policy details.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/honeypot-port/policy/{{policy_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud HSS ShowDecoyPortPolicyDetails --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ShowDecoyPortPolicyDetails --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "policy_id": "value",
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud HSS ShowDecoyPortPolicyDetails --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  policy_name
    string    Policy name
  port_list.[N].port
    integer    Port
  port_list.[N].protocol
    string    Protocol type.
    - "tcp"
    - "tcp6"
  os_type
    string    **Definition**
    OS Type
    **Range**
    - **Linux**
    - **Windows**
  white_ip.[N]
    array<string>    IP addresses
  host_list.[N]
    array<string>    Server list
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "host_list": [
    "string"
  ],
  "os_type": "Linux",
  "policy_name": "string",
  "port_list": [
    {
      "port": 0,
      "protocol": "tcp"
    }
  ],
  "white_ip": [
    "10.1.1.1"
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
