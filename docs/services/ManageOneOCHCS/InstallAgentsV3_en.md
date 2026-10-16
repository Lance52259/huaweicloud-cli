# InstallAgentsV3

Install agents to devices.
|SLA Item|Definition|
|-----|-----|
|Request Success Rate| ≥99.9%|
|Availability|Tier 1|
|Data Consistency|Whether data is consistent (the inconsistency duration is shorter than 1 minute).|
|Throughput|60 times/minute|
|TP50 request delay|500 ms|
|TP99.9 request Delay|1000 ms|


- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `POST /rest/moautoops/v3/agents/installation`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --targets.[N].credential.adminPwd
    optional    string    body    Indicates the admin user password, the field is mandatory when using WinRM protocol.
  --targets.[N].credential.adminUser
    optional    string    body    Indicates the admin user, the field is mandatory when using WinRM protocol.
  --targets.[N].credential.ip
    optional    string    body    the IP address for connecting to the host by SSH, multiple IPs split by ';', prioritize the use of mgmtIp.
  --targets.[N].credential.loginPwd
    optional    string    body    Indicates the login user password, the field is mandatory when using SSH2 protocol.
  --targets.[N].credential.loginUser
    optional    string    body    Indicates the login user, the field is mandatory when using SSH2 protocol.
  --targets.[N].credential.port
    optional    integer    body    the port for connecting to the host by SSH.
  --targets.[N].credential.protocol
    optional    string    body    security protocol. The value can be:
    * SSH2 (SSH connection protocol)
    * CredSSP (WinRM connection protocol)
    * Negotiate (WinRM connection protocol)
  --targets.[N].credential.rootPwd
    optional    string    body    Indicates the root user password, the field is mandatory when using SSH2 protocol.
  --targets.[N].credential.suCommand
    optional    string    body    switch to root command, the field is mandatory when using SSH2 protocol. The value can be:
    * auto (Automatic configuration)
    * su - root
    * sudo su - root
  --targets.[N].id
    optional    string    body    Indicates the device ResID.
  --targets.[N].useSystemPython
    optional    boolean    body    is using the system default Python.
```

## Examples

1. Run `hcloud ManageOneOCHCS InstallAgentsV3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneOCHCS InstallAgentsV3 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "targets": [
      {
        "credential": {
          "adminPwd": "value",
          "adminUser": "value",
          "ip": "value",
          "loginPwd": "value",
          "loginUser": "value",
          "port": 1,
          "protocol": "value",
          "rootPwd": "value",
          "suCommand": "value"
        },
        "id": "value",
        "useSystemPython": true
      }
    ]
  }
}
```

```bash
hcloud ManageOneOCHCS InstallAgentsV3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "targets": [
    {
      "id": "1F661798DB8934DD98EFBDBD63000B25",
      "message": "",
      "success": true
    },
    {
      "id": "1F661798DB8934DD98EFBDBD63000B26",
      "message": "",
      "success": true
    },
    {
      "id": "1F661798DB8934DD98EFBDBD63000B27",
      "message": "Connection refused. The winrm service is not available, or winrm is not available.",
      "success": false
    }
  ]
}
```

## Common Error Codes

No built-in error code data for this service.
