# ListCurrentAlarms

Query alarms of an application.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/application/v3.0/applications/{{application_id}}/current-alarms`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --x-language
    optional    string    header    Indicates a language information.
  --application_id
    required    string    path    Indicates the application ID.
  --condition
    optional    string    query    Indicates the filtering condition for the query.
```

## Examples

```bash
hcloud ManageOneSCHCS ListCurrentAlarms --cli-profile=profileName --application_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "alarms": [
    {
      "ackDst": 0,
      "ackUser": "",
      "ackUtc": 0,
      "acked": 0,
      "additionalInformation": "Generation condition ≥ 3%, Collected value when occurrence = 3.10872%, Occurrence time = 2020-04-26 21:31:00",
      "address": "127.0.0.1",
      "affectedService": "",
      "aggrGroupId": "",
      "aggrRootCsn": "",
      "aggrStatus": 0,
      "alarmGroupId": "100000",
      "alarmId": "0002000200010001",
      "alarmName": "Customized Monitoring CPU Usage Exceeds the Threshold",
      "arriveUtc": 1587907871373,
      "azoneId": "",
      "azoneName": "",
      "backedupOnSource": 0,
      "backupStatus": 0,
      "category": 1,
      "changeFlag": 1,
      "changedFields": [],
      "ckSource": 0,
      "clearCategory": 1,
      "clearDst": 0,
      "clearMatchStrategy": 0,
      "clearTime": 0,
      "clearType": 0,
      "clearUser": "",
      "clearUtc": 0,
      "cleared": 0,
      "comment": "",
      "commentUser": "",
      "commentUtc": 0,
      "corrGroupId": "\u0026236585\u0026",
      "count": 1,
      "csn": 236585,
      "dcId": "",
      "dcName": "",
      "deviceTypeId": "",
      "domain": "",
      "domainSubnetId": "",
      "endUtc": 1587907871,
      "eventType": 4,
      "extParams": {},
      "firstOccurDst": 0,
      "firstOccurTime": 1587936660000,
      "firstOccurUtc": 1587907860000,
      "identifier": 0,
      "invalidated": 0,
      "latestOccurDst": 0,
      "latestOccurTime": 1587936660000,
      "latestOccurUtc": 1587907860000,
      "locParseFlag": 0,
      "logicalRegionId": "02F3823319A13887B536D798285B7B82",
      "logicalRegionName": "CN North",
      "manufacturer": "",
      "matchKey": "OSS_3B3BCB9AA9113E84840459142DF68C3D_562958543421441_1",
      "meCategory": "CLOUD_VM",
      "meDn": "3B3BCB9AA9113E84840459142DF68C3D",
      "meName": "ecs-chenyanjia-0414-0001",
      "meType": "CLOUD_VM",
      "mergeGroupId": 236585,
      "mergeKey": "I+DuLM9diyISukRgaNpCcw",
      "merged": 1,
      "merged_alarms": [],
      "moDn": "",
      "moc": "ECS",
      "moi": "Host machine=1CAA3F0B-18F8-E611-B9BC-707990A21420, name=ecs-chenyanjia-0414-0001, ID=24e637ad-f459-489a-8a9d-d622765b4ae0",
      "nativeMeDn": "24e637ad-f459-489a-8a9d-d622765b4ae0",
      "nativeMoDn": "24e637ad-f459-489a-8a9d-d622765b4ae0",
      "nativeMoName": "",
      "occurDst": 0,
      "occurTime": 1587936660000,
      "occurUtc": 1587907860000,
      "originSystem": "OSS",
      "originSystemId": "0",
      "originSystemName": "OSS",
      "originSystemType": "OSS",
      "ownerUID": "",
      "probableCause": "",
      "productName": "",
      "reasonId": 0,
      "region": "Global",
      "regionId": "C4CA4238A0B933828DCC509A6F75849B",
      "reportNorth": 0,
      "resGroupId": "",
      "resPoolId": "",
      "resPoolName": "",
      "rootCsn": "",
      "ruleName": "",
      "serviceAffectedType": 0,
      "severity": 1,
      "shardId": 118,
      "specialAlarmStatus": 0,
      "subCsn": 0,
      "subRootCsn": "",
      "svcGroupId": "",
      "tenant": "",
      "tenantId": "",
      "userData": "",
      "vdcId": "c553789d-58f6-40dd-8f5d-81182a321c76",
      "vdcName": "APPVDC",
      "version": 57,
      "workOrderId": "",
      "workOrderSender": "",
      "workOrderStatus": "0",
      "workOrderUtc": 0
    }
  ],
  "total": 1
}
```

## Common Error Codes

No built-in error code data for this service.
