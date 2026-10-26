# UpdateSystemInstanceV2

Update system instances interface for 3rd.

- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `PUT /rest/system/v2/action/register`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Service-Host
    required    string    header    Host URL
  --connectParameters.certs
    required    string    body    Indicates the third-party system certificate.
  --connectParameters.restAuthType
    required    string    body    Indicates the authentication type used by the systems to be interconnected with ManageOne to authenticate ManageOne REST interfaces.
  --connectParameters.restPort
    required    integer    body    Indicates a northbound port, which can be accessed by the ManageOne using REST interfaces.
  --implementsFunctions.[N].feature
    required    string    body    Feature statement.
  --implementsFunctions.[N].urlList.[N].action
    required    string    body    Interface identifier.
  --implementsFunctions.[N].urlList.[N].actionUrl
    required    string    body    Interface url.
  --ip
    required    string    body    Indicates the floating IP address.
  --regionId
    required    string    body    Indicates the resource ID of the logical location.
  --systemType
    required    string    body    Indicates the system type.
  --systemVersion
    required    string    body    Indicates the system version.
  --connectParameters.extendParameters.[N].description
    optional    string    body    Indicates the description of the extended attribute.
  --connectParameters.extendParameters.[N].key
    optional    string    body    Indicates the key of the extended attribute.
  --connectParameters.extendParameters.[N].value
    optional    string    body    Indicates the value of the extended attribute.
  --connectParameters.snmpConnectParameters.authProtocol
    optional    string    body    Indicates the authorization and authentication protocol.
  --connectParameters.snmpConnectParameters.encodeProtocol
    optional    string    body    Indicates the data encryption protocol.
  --connectParameters.snmpConnectParameters.mibParameters.action
    optional    string    body    Indicates the OID of an alarm operation.
  --connectParameters.snmpConnectParameters.mibParameters.additionalInformation
    optional    string    body    Indicates the OID of additional information.
  --connectParameters.snmpConnectParameters.mibParameters.alarmGroupId
    optional    string    body    Indicates the OID of an alarm group ID.
  --connectParameters.snmpConnectParameters.mibParameters.alarmId
    optional    string    body    Indicates the OID of an alarm ID.
  --connectParameters.snmpConnectParameters.mibParameters.alarmName
    optional    string    body    Indicates the OID of an alarm name.
  --connectParameters.snmpConnectParameters.mibParameters.beginTime
    optional    string    body    Indicates the OID of the start time of alarm synchronization.
  --connectParameters.snmpConnectParameters.mibParameters.category
    optional    string    body    Indicates the OID of a notification type.
  --connectParameters.snmpConnectParameters.mibParameters.causes
    optional    string    body    Indicates the OID of an alarm cause.
  --connectParameters.snmpConnectParameters.mibParameters.clearCategory
    optional    string    body    Indicates the OID of an alarm clearance type.
  --connectParameters.snmpConnectParameters.mibParameters.clearUtc
    optional    string    body    Indicates the OID of the UTC time when an alarm is cleared.
  --connectParameters.snmpConnectParameters.mibParameters.corrGroupId
    optional    string    body    Indicates the OID of an associated alarm group ID.
  --connectParameters.snmpConnectParameters.mibParameters.csn
    optional    string    body    Indicates the OID of an alarm serial number.
  --connectParameters.snmpConnectParameters.mibParameters.description
    optional    string    body    Indicates the OID of the description.
  --connectParameters.snmpConnectParameters.mibParameters.endTime
    optional    string    body    Indicates the OID of the end time of alarm synchronization.
  --connectParameters.snmpConnectParameters.mibParameters.identifier
    optional    string    body    Indicates the OID of an alarm cause.
  --connectParameters.snmpConnectParameters.mibParameters.meName
    optional    string    body    Indicates the OID of an alarm object name.
  --connectParameters.snmpConnectParameters.mibParameters.moc
    optional    string    body    Indicates the OID of an alarm object type.
  --connectParameters.snmpConnectParameters.mibParameters.moi
    optional    string    body    Indicates the OID of the alarm location information.
  --connectParameters.snmpConnectParameters.mibParameters.nativeMeDn
    optional    string    body    Indicates the OID of an alarm object.
  --connectParameters.snmpConnectParameters.mibParameters.occurUtc
    optional    string    body    Indicates the OID of the UTC time when an alarm is generated.
  --connectParameters.snmpConnectParameters.mibParameters.opDescription
    optional    string    body    Indicates the OID of the operation result description.
  --connectParameters.snmpConnectParameters.mibParameters.opResult
    optional    string    body    Indicates the OID of the operation result.
  --connectParameters.snmpConnectParameters.mibParameters.originSystem
    optional    string    body    Indicates the OID of a source system name.
  --connectParameters.snmpConnectParameters.mibParameters.reasonId
    optional    string    body    Indicates the OID of an alarm cause.
  --connectParameters.snmpConnectParameters.mibParameters.repairAction
    optional    string    body    Indicates the OID of the handling suggestions.
  --connectParameters.snmpConnectParameters.mibParameters.serviceAffectedType
    optional    string    body    Indicates the ID of the affected service.
  --connectParameters.snmpConnectParameters.mibParameters.severity
    optional    string    body    Indicates the OID of the alarm severity.
  --connectParameters.snmpConnectParameters.mibParameters.synSerialNo
    optional    string    body    Indicates the OID of an alarm synchronization number.
  --connectParameters.snmpConnectParameters.snmpIp
    optional    string    body    SNMP server float ip.
  --connectParameters.snmpConnectParameters.snmpPassWord
    optional    string    body    Indicates the SNMP authentication password.
  --connectParameters.snmpConnectParameters.snmpPort
    optional    integer    body    Indicates a northbound port, which can be accessed by ManageOne using the SNMP protocol.
  --connectParameters.snmpConnectParameters.snmpTrapIps
    optional    string    body    SNMP trap ip list.
  --connectParameters.snmpConnectParameters.snmpUserName
    optional    string    body    Indicates the SNMP authentication password.
  --connectParameters.snmpConnectParameters.snmpVersion
    optional    string    body    Indicates the SNMP version supported.
  --description
    optional    string    body    Indicates the description.
  --parentSystemName
    optional    string    body    Parent system.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneOCHCS UpdateSystemInstanceV2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneOCHCS UpdateSystemInstanceV2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "connectParameters": {
      "certs": "value",
      "extendParameters": [
        {
          "description": "value",
          "key": "value",
          "value": "value"
        }
      ],
      "restAuthType": "value",
      "restPort": 1,
      "snmpConnectParameters": {
        "authProtocol": "value",
        "encodeProtocol": "value",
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
        "snmpIp": "value",
        "snmpPassWord": "value",
        "snmpPort": 1,
        "snmpTrapIps": "value",
        "snmpUserName": "value",
        "snmpVersion": "value"
      }
    },
    "description": "value",
    "implementsFunctions": [
      {
        "feature": "value",
        "urlList": [
          {
            "action": "value",
            "actionUrl": "value"
          }
        ]
      }
    ],
    "ip": "value",
    "parentSystemName": "value",
    "regionId": "value",
    "systemType": "value",
    "systemVersion": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneOCHCS UpdateSystemInstanceV2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "description": "success",
  "language": "en_us"
}
```

## Common Error Codes

No built-in error code data for this service.
