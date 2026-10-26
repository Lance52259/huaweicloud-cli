# UpdateSystemInstance

Update system instances interface for 3rd.

- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `PUT /rest/system/v1/action/register`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Service-Host
    required    string    header    Indicates the third-party system floating IP address.
  --connectParameters.authProtocol
    required    string    body    Indicates the authorization and authentication protocol.
  --connectParameters.certs
    required    string    body    Indicates the third-party system certificate.
  --connectParameters.encodeProtocol
    required    string    body    Indicates the data encryption protocol.
  --connectParameters.restAuthType
    required    string    body    Indicates the authentication type used by the systems to be interconnected with ManageOne to authenticate ManageOne REST interfaces.
  --connectParameters.restPort
    required    integer    body    Indicates a northbound port, which can be accessed by the ManageOne using REST interfaces.
  --implementsUrls.[N]
    required    array<string>    body    Indicates the list of interfaces that are implemented.
  --prefixUrl
    required    string    body    Indicates the URL prefix.
  --regionId
    required    string    body    Indicates the resource ID of the logical location.
  --systemType
    required    string    body    Indicates the system type.
  --systemVersion
    required    string    body    Indicates the system version.
  --capableUrls.[N]
    optional    array<string>    body    Indicates the list of interfaces that are implemented.
  --connectParameters.extendParameters.[N].description
    optional    string    body    Indicates the description of the extended attribute.
  --connectParameters.extendParameters.[N].key
    optional    string    body    Indicates the key of the extended attribute.
  --connectParameters.extendParameters.[N].value
    optional    string    body    Indicates the value of the extended attribute.
  --connectParameters.mibParameters.action
    optional    string    body    Indicates the OID of an alarm operation.
  --connectParameters.mibParameters.additionalInformation
    optional    string    body    Indicates the OID of additional information.
  --connectParameters.mibParameters.alarmGroupId
    optional    string    body    Indicates the OID of an alarm group ID.
  --connectParameters.mibParameters.alarmId
    optional    string    body    Indicates the OID of an alarm ID.
  --connectParameters.mibParameters.alarmName
    optional    string    body    Indicates the OID of an alarm name.
  --connectParameters.mibParameters.beginTime
    optional    string    body    Indicates the OID of the start time of alarm synchronization.
  --connectParameters.mibParameters.category
    optional    string    body    Indicates the OID of a notification type.
  --connectParameters.mibParameters.causes
    optional    string    body    Indicates the OID of an alarm cause.
  --connectParameters.mibParameters.clearCategory
    optional    string    body    Indicates the OID of an alarm clearance type.
  --connectParameters.mibParameters.clearUtc
    optional    string    body    Indicates the OID of the UTC time when an alarm is cleared.
  --connectParameters.mibParameters.corrGroupId
    optional    string    body    Indicates the OID of an associated alarm group ID.
  --connectParameters.mibParameters.csn
    optional    string    body    Indicates the OID of an alarm serial number.
  --connectParameters.mibParameters.description
    optional    string    body    Indicates the OID of the description.
  --connectParameters.mibParameters.endTime
    optional    string    body    Indicates the OID of the end time of alarm synchronization.
  --connectParameters.mibParameters.identifier
    optional    string    body    Indicates the OID of an alarm cause.
  --connectParameters.mibParameters.meName
    optional    string    body    Indicates the OID of an alarm object name.
  --connectParameters.mibParameters.moc
    optional    string    body    Indicates the OID of an alarm object type.
  --connectParameters.mibParameters.moi
    optional    string    body    Indicates the OID of the alarm location information.
  --connectParameters.mibParameters.nativeMeDn
    optional    string    body    Indicates the OID of an alarm object.
  --connectParameters.mibParameters.occurUtc
    optional    string    body    Indicates the OID of the UTC time when an alarm is generated.
  --connectParameters.mibParameters.opDescription
    optional    string    body    Indicates the OID of the operation result description.
  --connectParameters.mibParameters.opResult
    optional    string    body    Indicates the OID of the operation result.
  --connectParameters.mibParameters.originSystem
    optional    string    body    Indicates the OID of a source system name.
  --connectParameters.mibParameters.reasonId
    optional    string    body    Indicates the OID of an alarm cause.
  --connectParameters.mibParameters.repairAction
    optional    string    body    Indicates the OID of the handling suggestions.
  --connectParameters.mibParameters.serviceAffectedType
    optional    string    body    Indicates the ID of the affected service.
  --connectParameters.mibParameters.severity
    optional    string    body    Indicates the OID of the alarm severity.
  --connectParameters.mibParameters.synSerialNo
    optional    string    body    Indicates the OID of an alarm synchronization number.
  --connectParameters.snmpPassWord
    optional    string    body    Indicates the SNMP authentication password.
  --connectParameters.snmpPort
    optional    integer    body    Indicates a northbound port, which can be accessed by ManageOne using the SNMP protocol.
  --connectParameters.snmpUserName
    optional    string    body    Indicates the SNMP authentication password.
  --connectParameters.snmpVersion
    optional    string    body    Indicates the SNMP version supported.
  --description
    optional    string    body    Indicates the description.
  --ip
    optional    string    body    Indicates the floating IP address.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneOCHCS UpdateSystemInstance --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneOCHCS UpdateSystemInstance --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "capableUrls": [
      {}
    ],
    "connectParameters": {
      "authProtocol": "value",
      "certs": "value",
      "encodeProtocol": "value",
      "extendParameters": [
        {
          "description": "value",
          "key": "value",
          "value": "value"
        }
      ],
      "mibParameters": {
        "action": "value",
        "additionalInformation": "value",
        "alarmGroupId": "value",
        "alarmId": "value",
        "alarmName": "value",
        "beginTime": "value",
        "category": "value",
        "causes": "value",
        "clearCategory": "value",
        "clearUtc": "value",
        "corrGroupId": "value",
        "csn": "value",
        "description": "value",
        "endTime": "value",
        "identifier": "value",
        "meName": "value",
        "moc": "value",
        "moi": "value",
        "nativeMeDn": "value",
        "occurUtc": "value",
        "opDescription": "value",
        "opResult": "value",
        "originSystem": "value",
        "reasonId": "value",
        "repairAction": "value",
        "serviceAffectedType": "value",
        "severity": "value",
        "synSerialNo": "value"
      },
      "restAuthType": "value",
      "restPort": 1,
      "snmpPassWord": "value",
      "snmpPort": 1,
      "snmpUserName": "value",
      "snmpVersion": "value"
    },
    "description": "value",
    "implementsUrls": [
      {}
    ],
    "ip": "value",
    "prefixUrl": "value",
    "regionId": "value",
    "systemType": "value",
    "systemVersion": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneOCHCS UpdateSystemInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "descrption": "success",
  "language": "zh_cn"
}
```

## Common Error Codes

No built-in error code data for this service.
