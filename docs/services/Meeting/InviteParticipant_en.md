# InviteParticipant

This API is used to invite participants to a meeting.

- Service: Meeting (Meeting)
- API Version: v1
- Request: `POST /v1/mmc/control/conferences/participants`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Conference-Authorization
    required    string    header    Meeting control token, which is obtained through the API for [[obtaining a meeting control token](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0027.html)].
  --conferenceID
    required    string    query    Meeting ID.
  --attendees.[N].name
    required    string    body    Participant name or alias. The value can contain up to 96 characters.
  --attendees.[N].phone
    required    string    body    Phone number. (Both the SIP and tel number formats are supported.) The value can contain up to 127 characters. phone, email, or sms must be specified.
    If type is set to telepresence and the device used to join the meeting is a triple-screen telepresence, set this parameter to the middle screen number.
  --attendees.[N].type
    required    string    body    The default value is defined by the Huawei Cloud Meeting server. The enumerated values are as follows:
    * normal: soft client.
    * telepresence: telepresence. For uni-screen and triple-screen telepresence, use this value. This field is reserved.
    * terminal: meeting room or hard terminal.
    * outside: external participant.
    * mobile: mobile number.
    * telephone: telephone number. This field is reserved.
  --attendees.[N].accountId
    optional    string    body    Participant account, which is compatible with terminals of earlier versions. If userUUID is not specified, Huawei Cloud Meeting Management Platform queries the participant using accountId.
  --attendees.[N].deptName
    optional    string    body    Department name. The value can contain up to 128 characters.
  --attendees.[N].deptUUID
    optional    string    body    Department ID. The value can contain up to 64 characters.
  --attendees.[N].email
    optional    string    body    Email address. The value can contain up to 255 characters. phone, email, or sms must be specified. (No notification is sent to participants invited during the meeting.)
  --attendees.[N].phone2
    optional    string    body    Reserved field. The value types are the same as those of the phone parameter.
    If type is set to telepresence and the device used to join the meeting is a triple-screen telepresence, set this parameter to the left screen number.
  --attendees.[N].phone3
    optional    string    body    Reserved field. The value types are the same as those of the phone parameter.
    If type is set to telepresence and the device used to join the meeting is a triple-screen telepresence, set this parameter to the right screen number.
  --attendees.[N].role
    optional    integer    body    Participant role in the meeting.
    * 0: common participant.
    * 1: meeting host.
    Default value: 0.
  --attendees.[N].sms
    optional    string    body    Mobile number for receiving SMS notifications. The value can contain up to 32 characters. phone, email, or sms must be specified. (No notification is sent to participants invited during the meeting.)
  --attendees.[N].userUUID
    optional    string    body    Participant UUID.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Meeting InviteParticipant --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Meeting InviteParticipant --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "attendees": [
      {
        "accountId": "nanjinghuiyizhongxin",
        "deptName": "Greater China Sales Department",
        "deptUUID": "16888",
        "email": "",
        "name": "Najing Site",
        "phone": "+991111234666",
        "phone2": "",
        "phone3": "",
        "role": 0,
        "sms": "",
        "type": "normal",
        "userUUID": "2b8a5f45123d459ebacb8ef8ea32ed66"
      }
    ]
  },
  "query": {
    "conferenceID": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Meeting InviteParticipant --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Error response example (HTTP 500)

```json
{
  "error_code": "MMC.111072065",
  "error_msg": "CONF_NOT_FOUND_OR_AUTH_FAILED"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
