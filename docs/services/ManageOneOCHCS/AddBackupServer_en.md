# AddBackupServer

configure the backup server

- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `PUT /rest/mounibackupservice/v1/register/bkserver`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --ip
    required    string    body    IP address of the node where the backup file is located
  --port
    required    string    body    Port number of the node where the backup file is located
  --regionName
    required    string    body    Region Name
  --shareDir
    required    string    body    Root directory of backup files
  --tranProtocol
    required    string    body    Transmission Protocol Type,SFTP
  --userName
    required    string    body    Login User Name
  --userWord
    required    string    body    Login password
  --region
    optional    string    body    Indicates the global region ID,the value is Global
  --regionId
    optional    string    body    Region id
  --shareDirGlobal
    optional    string    body    Root directory of backup files - Global
```

## Examples

1. Run `hcloud ManageOneOCHCS AddBackupServer --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneOCHCS AddBackupServer --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "ip": "value",
    "port": "value",
    "region": "value",
    "regionId": "value",
    "regionName": "value",
    "shareDir": "value",
    "shareDirGlobal": "value",
    "tranProtocol": "value",
    "userName": "value",
    "userWord": "value"
  }
}
```

```bash
hcloud ManageOneOCHCS AddBackupServer --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "resultCode": "success"
}
```

## Common Error Codes

No built-in error code data for this service.
