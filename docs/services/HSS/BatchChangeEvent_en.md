# BatchChangeEvent

This API is used to handle all alarms.

- Service: HSS (HSS)
- API Version: v5
- Request: `POST /v5/{{project_id}}/event/batch-operate`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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
  --event_type
    required    integer    body    **Definition**
    Event type.
    **Range**
      - **1001**: common malware
      - **1002**: virus
      - **1003**: worm
      - **1004**: Trojan
      - **1005**: botnet
      - **1006**: backdoor
      - **1010**: rootkit
      - **1011**: ransomware
      - **1012**: hacker tool
      - **1015**: web shell
      - **1016**: mining
      - **1017**: reverse shell
      - **2001**: common vulnerability exploit
      - **2012**: remote code execution
      - **2047**: Redis vulnerability exploit
      - **2048**: Hadoop vulnerability exploit
      - **2049**: MySQL vulnerability exploit
      - **3002**: file privilege escalation
      - **3003**: process privilege escalation
      - **3004**: critical file change
      - **3005**: file/directory change
      - **3007**: abnormal process behavior
      - **3015**: high-risk command execution
      - **3018**: abnormal shell
      - **3027**: suspicious crontab task
      - **3029**: system protection disabled
      - **3030**: backup deletion
      - **3031**: suspicious registry operations
      - **3036**: container image blocking
      - **4002**: brute-force attack
      - **4004**: abnormal login
      - **4006**: invalid accounts
      - **4014**: account added
      - **4020**: password theft
      - **6002**: port scan
      - **6003**: server scan
      - **13001**: Kubernetes event deletion
      - **13002**: abnormal pod behavior
      - **13003**: user information enumeration
      - **13004**: cluster role binding
  --handler
    required    string    body    **Definition**
    Remarks. This parameter is available only for handled alarms.
    **Range**
    The value can contain 1 to 256 characters.
  --operate_type
    required    string    body    **Definition**
    Handling method.
    **Range**
    - **mark_as_handled**: Mark as handled
    - **ignore**: Ignore
    - **add_to_alarm_whitelist**: Add to alarm whitelist
    - **add_to_login_whitelist**: Add to login whitelist
    - **isolate_and_kill**: Isolate and kill
    - **unhandle**: Cancel manual handling
    - **do_not_ignore**: Unignore
    - **remove_from_alarm_whitelist**: Remove from the alarm whitelist
    - **remove_from_login_whitelist**: Remove from the login whitelist
    - **do_not_isolate_or_kill**: Cancel isolation and killing
  --category
    optional    string    body    Alarm category. The options are as follows:
    - **container**
    - **host**
```

## Examples

1. Run `hcloud HSS BatchChangeEvent --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS BatchChangeEvent --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "category": "value",
    "event_type": 1,
    "handler": "value",
    "operate_type": "value"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

```bash
hcloud HSS BatchChangeEvent --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
