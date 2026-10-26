# SearchCorpResources

This API is used by the enterprise administrator to query enterprise resource orders based on the search criteria.

- Service: Meeting (Meeting)
- API Version: v1
- Request: `GET /v1/usg/dcs/corp/resource-list`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Access-Token
    required    string    header    Token authentication. Use the value of accessToken in the response to the request for [[Authenticating an App ID](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0311.html)].
  --endExpireDate
    optional    integer    query    If this parameter is specified, resources whose expiration time is earlier than the specified date are queried.
  --limit
    optional    integer    query    Number of records to be queried.
    Default value: 10.
  --offset
    optional    integer    query    Query offset. If the value exceeds the maximum number of records available, records on the last page are returned.
    Default value: 0.
  --orderId
    optional    string    query    Order ID.
  --searchKey
    optional    string    query    Search criteria. Fuzzy search by resourceId is supported.
  --startExpireDate
    optional    integer    query    If this parameter is specified, resources whose expiration time is later than the specified date are queried.
  --status
    optional    integer    query    Order status.
    - 0: normal.
    - 1: expired.
    - 2: disabled.
  --type
    optional    string    query    Resource type.
    - VMR: cloud meeting room.
    - CONF_CALL: concurrent participant.
    - HARD_1080P: 1080p hard terminal access account.
    - HARD_720P: 720p hard terminal access account.
    - SOFT: user account.
    - ROOM: whiteboard account.
    - LIVE: live broadcast port.
    - RECORD: recording storage space.
    - HARD_THIRD_PARTY: third-party hard terminal access account.
    - HUAWEI_VISION: smart TV account.
    > When webinar resources are queried, set type to VMR.
  --typeId
    optional    string    query    Resource type ID. For example, if you want to query five-participant cloud meeting rooms, set this parameter to the ID of the five-participant cloud meeting room package.
  --vmrMode
    optional    integer    query    Cloud meeting room mode. This parameter is valid only when type is set to VMR.
    * 0: personal meeting ID.
    * 1: cloud meeting room.
    * 2: webinar.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Meeting SearchCorpResources --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Meeting SearchCorpResources --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "endExpireDate": 1,
    "limit": 1,
    "offset": 1,
    "orderId": "value",
    "searchKey": "value",
    "startExpireDate": 1,
    "status": 1,
    "type": "value",
    "typeId": "value",
    "vmrMode": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Meeting SearchCorpResources --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  offset
    integer    Number of the query start page. The value starts from 0.
  limit
    integer    Number of records displayed per page.
    Default value: 10.
  count
    integer    Total number of records.
  data.[N].id
    string    Uniquely identifies a resource. If the request carries this parameter, the parameter value is used. Otherwise, the backend automatically generates a UUID.
  data.[N].type
    string    Resource type.
    - VMR: cloud meeting room.
    - CONF_CALL: concurrent participant.
    - HARD_1080P: 1080p hard terminal access account.
    - HARD_720P: 720p hard terminal access account.
    - SOFT: user account.
    - ROOM: whiteboard account.
    - LIVE: live broadcast port.
    - RECORD: recording storage space.
    - HARD_THIRD_PARTY: third-party hard terminal access account.
    - HUAWEI_VISION: smart TV account.
    - IDEA_HUB: ideahub
  data.[N].typeId
    string    Resource type ID. For example, if the resource type is cloud meeting room package, the value of this parameter is the ID of the cloud meeting room package.
  data.[N].typeDesc
    string    Description of the resource type. For example, if the resource type is cloud meeting room package, the value of this parameter is the name of the cloud meeting room package.
  data.[N].vmrMode
    integer    Cloud meeting room mode.
    * 0: personal meeting ID.
    * 1: cloud meeting room.
    * 2: webinar.
  data.[N].count
    integer    Resource quantity.
  data.[N].expireDate
    integer    UTC time when the resource expires.
  data.[N].orderId
    string    Order ID corresponding to the resource.
  data.[N].status
    integer    Resource status.
    - 0: normal.
    - 1: expired.
    - 2: disabled.
  data.[N].editable
    boolean    Whether a resource can be edited or deleted. If the value is false, buttons for modifying or deleting resources must be hidden on the GUI.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 1,
  "data": [
    {
      "count": 10,
      "createDate": 1621791436677,
      "editable": true,
      "expireDate": 1640966400000,
      "id": "1747cfe902c34631999975417bf6bc1a",
      "orderId": "95152407f7f147149e7f3e8e5e4a84bc",
      "status": 0,
      "type": "VMR",
      "typeDesc": "Webinar_1000 audiences",
      "typeId": 2001000,
      "uncommercialType": null,
      "vmrMode": 2
    }
  ],
  "limit": 10,
  "offset": 0
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
