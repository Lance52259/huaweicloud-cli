# ShowMyInfo

This API is used by an enterprise user to query personal details.

- Service: Meeting (Meeting)
- API Version: v1
- Request: `GET /v1/usg/dcs/member`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Access-Token
    required    string    header    Token authentication. Use the value of accessToken in the response to the request for [[Authenticating an App ID](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0311.html)].
```

## Examples

```bash
hcloud Meeting ShowMyInfo --cli-profile=profileName --X-Access-Token=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    User ID.
  userAccount
    string    Huawei Cloud Meeting account.
  name
    string    User's name.
  englishName
    string    English name.
  phone
    string    Mobile number.
  country
    string    Country or region that the mobile number of the user belongs to.
  email
    string    Email address.
  sipNum
    string    SIP number.
  vmrList.[N].id
    string    Cloud meeting room ID.
    > It matches vmrID in the API for [[creating a meeting](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0014.html)].
  vmrList.[N].vmrId
    string    Fixed meeting ID of the cloud meeting room.
    > It matches vmrConferenceID in the response of calling the API for [[creating a meeting](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0014.html)].
  vmrList.[N].vmrName
    string    Cloud meeting room name.
  vmrList.[N].vmrMode
    integer    Cloud meeting room mode.
    * 0: personal meeting ID.
    * 1: cloud meeting room.
    * 2: webinar.
  vmrList.[N].vmrPkgId
    string    ID of the cloud meeting room package. This parameter is returned only for cloud meeting rooms.
  vmrList.[N].vmrPkgName
    string    Name of the cloud meeting room package. This parameter is returned only for cloud meeting rooms.
  vmrList.[N].vmrPkgParties
    integer    Number of concurrent participants in the cloud meeting room package. This parameter is returned only for cloud meeting rooms.
  vmrList.[N].vmrPkgLength
    integer    Meeting duration of the cloud meeting room package. If the value is 0, the meeting duration is unlimited. This parameter is returned only for cloud meeting rooms.
  vmrList.[N].status
    integer    Cloud meeting room status.
    * 0: normal.
    * 1: disabled.
    * 2: unallocated.
  deptCode
    string    Department code.
  deptName
    string    Department name.
  deptNamePath
    string    Department name path.
  userType
    integer    User type.
    - 2: enterprise member.
  adminType
    integer    Administrator type.
    - 0: default (super) administrator.
    - 1: common administrator.
    - 2: common enterprise member (This value is valid only when UserType is set to 2.)
  signature
    string    Signature.
  title
    string    Job title.
  desc
    string    Remarks.
  corp.id
    string    Enterprise ID.
  corp.name
    string    Enterprise name.
  corp.address
    string    Enterprise address.
  corp.adminName
    string    Administrator name.
  corp.account
    string    Administrator account.
  corp.phone
    string    Administrator's mobile number.
  corp.country
    string    Country or region that the administrator's mobile number belongs to.
  corp.email
    string    Administrator's email address.
  corp.enableSMS
    boolean    Whether to send meeting notifications by SMS message.
  corp.enableCloudDisk
    boolean    Whether Clouddrive is enabled.
  corp.enablePstn
    boolean    Whether PSTN is enabled.
  corp.autoUserCreate
    boolean    Whether automatic user registration is enabled.
  corp.corpType
    integer    Enterprise type.
  function.enableRoom
    boolean    Whether to enable the intelligent whiteboard collaboration function. If the function is enabled, the account is used for the intelligent collaborative whiteboard and occupies the whiteboard resources in the enterprise. If the whiteboard resources are insufficient, the function cannot be enabled.
    Default value: false.
  devType.model
    string    Device model.
  devType.deviceSize
    string    Device dimensions.
  devType.purchaseChannel
    string    Device purchase channel.
  status
    integer    User status.
    * 0: normal.
    * 1: disabled.
  sortLevel
    integer    Sequence number in the corporate directory. A smaller value indicates a higher position in the corporate directory.
  hidePhone
    boolean    Whether to hide the mobile number.
  visionAccount
    string    Unique smart TV account.
  thirdAccount
    string    Third-party user ID.
  license
    integer    License.
    * 0: commercial use.
    * 1: free trial.
  activeTime
    integer    Activation time (UTC timestamp).
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "adminType": 2,
  "corp": {
    "account": "d74cf0a5c7804860a131ec6067a10fc6",
    "address": "address",
    "adminName": "d74cf0a5c7804860a131ec6067a10fc6",
    "autoUserCreate": false,
    "country": "chinaPR",
    "email": "email@huawei.com",
    "enableCloudDisk": false,
    "enablePstn": true,
    "enableSMS": true,
    "id": "56921",
    "name": "d74cf0a5c7804860a131ec6067a10fc6",
    "phone": "+86123456789"
  },
  "country": "chinaPR",
  "deptCode": "1",
  "deptName": "root department",
  "deptNamePath": "root department",
  "desc": "desc",
  "email": "email@huawei.com",
  "englishName": "englishName",
  "function": {
    "enableRoom": true
  },
  "hidePhone": false,
  "id": "f521bebcbb27422cb3241c4cb19942c5",
  "name": "name",
  "phone": "+86123456789",
  "signature": "signature-info",
  "sipNum": "+8657198480",
  "sortLevel": 10000,
  "status": 0,
  "title": "manager",
  "userAccount": "a8f38c4577ab4c6db589fcfada4d5a9a",
  "userType": 2,
  "vmrList": [
    {
      "id": "2c908bc76f61a5f2016f61bbfdf5039b",
      "status": "0",
      "vmrId": "912992631",
      "vmrMode": 0,
      "vmrName": "Zhang san‘s cloud meeting room",
      "vmrPkgId": null,
      "vmrPkgLength": null,
      "vmrPkgName": null,
      "vmrPkgParties": null
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "USG.000000002",
  "error_msg": "Server internal error",
  "request_id": "208b6e4c92074487bc43292f8554561e"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "USG.000000004",
  "error_msg": "Illegal request",
  "request_id": "208b6e4c92074487bc43292f8554561e"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
