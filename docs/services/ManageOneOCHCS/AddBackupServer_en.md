# AddBackupServer

configure the backup server

- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `PUT /rest/mounibackupservice/v1/register/bkserver`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneOCHCS AddBackupServer --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneOCHCS AddBackupServer --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneOCHCS AddBackupServer --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "resultCode": "success"
}
```

## Common Error Codes

No built-in error code data for this service.
