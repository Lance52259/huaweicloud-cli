# AddAccessSystem

backup registration

- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `POST /rest/mounibackupservice/v1/access`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --backupType.[N]
    required    array<string>    body    Supported Backup Types,["full","increment"]
  --ip
    required    string    body    Access system access IP address
  --port
    required    string    body    Access System Access Port
  --region
    required    string    body    Area Name
  --systemType
    required    string    body    Access System Name
  --tranProtocal.[N]
    required    array<string>    body    Supported Transport Protocols,["SFTP"]
  --actionJson.backupaction
    optional    string    body    Delivering Backup Task Url
  --actionJson.backuppolicy
    optional    string    body    Backup Policy Actions Url
  --actionJson.bkserver
    optional    string    body    Backup Server Operations Url
  --actionJson.connection
    optional    string    body    Verify Connectivity Url
  --actionJson.subsystem
    optional    string    body    Query Subsystem Url
  --actionJson.taskstatus
    optional    string    body    Querying Task Status Url
  --regionId
    optional    string    body    Region id
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneOCHCS AddAccessSystem --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneOCHCS AddAccessSystem --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "actionJson": {
      "backupaction": "value",
      "backuppolicy": "value",
      "bkserver": "value",
      "connection": "value",
      "subsystem": "value",
      "taskstatus": "value"
    },
    "backupType": [
      {}
    ],
    "ip": "value",
    "port": "value",
    "region": "value",
    "regionId": "value",
    "systemType": "value",
    "tranProtocal": [
      {}
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneOCHCS AddAccessSystem --cli-profile=profileName --cli-jsonInput=request.json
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
