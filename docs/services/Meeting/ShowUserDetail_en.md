# ShowUserDetail

This API is used by an enterprise administrator to query details about an enterprise user.

- Service: Meeting (Meeting)
- API Version: v1
- Request: `GET /v1/usg/dcs/corp/member/{{account}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Access-Token
    required    string    header    Token authentication. Use the value of accessToken in the response to the request for [[Authenticating an App ID](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0311.html)].
  --account
    required    string    path    User account.
    * If the account and password authentication mode is used, the value is a Huawei Cloud Meeting account.
    * If the app ID authentication mode is used, the value is a third-party user ID.
  --accountType
    optional    integer    query    Account type.
    * 0: Huawei Cloud Meeting account, which is used for account and password authentication.
    * 1：: third-party user ID, which is used for app ID authentication.
    Default value: 0.
```

## Examples

```bash
hcloud Meeting ShowUserDetail --cli-profile=profileName --X-Access-Token=value --account=value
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
  "activeTime": 1601221696783,
  "adminType": 2,
  "corp": null,
  "country": "chinaPR",
  "deptCode": "1",
  "deptName": "root department",
  "deptNamePath": "root department",
  "desc": "modDesc",
  "devType": {
    "deviceSize": null,
    "model": null,
    "purchaseChannel": null
  },
  "email": "modEmail@huawei.com",
  "englishName": "modEnglishName",
  "function": {
    "enableRoom": true
  },
  "hidePhone": true,
  "id": "f521bebcbb27422cb3241c4cb19942c5",
  "license": 0,
  "name": "modName",
  "phone": "+86123456789",
  "signature": "modSignature",
  "sipNum": "+8657198480",
  "sortLevel": 1,
  "status": 1,
  "thirdAccount": "thirdAccount",
  "title": "modTitle",
  "userAccount": "3e48b79b660e403cb5e0208f7be83961",
  "userType": 2,
  "visionAccount": null,
  "vmrList": [
    {
      "id": "2c908bc76f61a5f2016f61bbfdf5039b",
      "status": "0",
      "vmrId": "912992631",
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
  "error_code": "USG.201040000",
  "error_msg": "The user does not exist.",
  "request_id": "0616ed429fd04cdbb1a0846802b58e62"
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
