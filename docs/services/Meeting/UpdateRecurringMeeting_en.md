# UpdateRecurringMeeting

This API is used to edit an upcoming recurring meeting series.

- Service: Meeting (Meeting)
- API Version: v1
- Request: `PUT /v1/mmc/management/cycleconferences`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Access-Token
    required    string    header    Token authentication. Use the value of accessToken in the response to the request for [[Authenticating an App ID](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0311.html)].
  --X-Authorization-Type
    optional    string    header    Whether the request is sent from a third-party portal.
  --X-Site-Id
    optional    string    header    ID of the HCS Online site where the authentication is performed.
  --conferenceID
    required    string    query    Meeting ID.
  --userUUID
    optional    string    query    UUID of the user (registered on the USG).
  --mediaTypes
    required    string    body    Media type of the meeting.
    The value consists of one or multiple enumerated values, which are separated by commas (,). The enumerated values are as follows:
    * Voice: voice.
    * Video: SD video.
    * HDVideo: HD video (This enumerated value and Video are mutually exclusive. If both values are specified, the system uses Video).
    * Telepresence: telepresence (This enumerated value is mutually exclusive with HDVideo and Video. If all the three values are specified, the system uses Telepresence.) This field is reserved.
    * Data: multimedia (This enumerated value is determined by the system configuration.)
  --attendees.[N].accountId
    optional    string    body    Account ID of a participant.
    * In the account/password authentication scenario, this parameter is optional. Use the ID of a Huawei Cloud Meeting account.
    * In the app ID authentication scenario, this parameter is mandatory. Use the ID of a third-party user. The appId parameter must be carried.
  --attendees.[N].address
    optional    string    body    Information about the meeting room where a terminal is located. This field is reserved.
  --attendees.[N].appId
    optional    string    body    App ID. You can create an app ID for an app only once. For details, see [[Requesting an App ID](https://support.huaweicloud.com/intl/en-us/devg-meeting/meeting_20_0011.html#section1)].
  --attendees.[N].deptName
    optional    string    body    Department name. The value can contain up to 128 characters.
  --attendees.[N].deptUUID
    optional    string    body    Department ID. The value can contain up to 64 characters.
  --attendees.[N].email
    optional    string    body    Email address. The value can contain up to 255 characters.
    * In the account/password authentication scenario, phone, email, or sms must be specified. (This parameter is used to send notifications about meeting scheduling, update, and cancellation.)
  --attendees.[N].isAutoInvite
    optional    integer    body    Whether to automatically invite participants when the meeting starts. The default value is defined in the enterprise-level configuration.
    * 0: Do not automatically invite participants.
    * 1: Automatically invite participants.
  --attendees.[N].isMute
    optional    integer    body    Whether to automatically mute a participant when the participant joins the meeting. This parameter is valid only when the participant is invited to an ongoing meeting.
    * 0: Do not mute participants automatically.
    * 1: Mute participants automatically.
  --attendees.[N].name
    optional    string    body    Participant name or alias. The value can contain up to 96 characters.
  --attendees.[N].phone
    optional    string    body    * In the account/password authentication scenario, this parameter is mandatory. The value can be a SIP number or telephone number. The value can contain up to 127 characters. phone, email, or sms must be specified.
    * In the app ID authentication scenario, this parameter is optional.
  --attendees.[N].phone2
    optional    string    body    Reserved field. The value types are the same as those of the phone parameter.
  --attendees.[N].phone3
    optional    string    body    Reserved field. The value types are the same as those of the phone parameter.
  --attendees.[N].role
    optional    integer    body    Participant role in the meeting. Default value: 0.
    * 0: common participant.
    * 1: meeting host.
  --attendees.[N].sms
    optional    string    body    Mobile number for receiving SMS notifications. The value can contain up to 32 characters.
    * In the account/password authentication scenario, phone, email, or sms must be specified. (This parameter is used to send notifications about meeting scheduling, update, and cancellation.)
  --attendees.[N].type
    optional    string    body    The default value is defined by the Huawei Cloud Meeting server. The enumerated values are as follows:
    * normal: soft client.
    * telepresence: telepresence. For uni-screen and triple-screen telepresence, use this value. This field is reserved.
    * terminal: meeting room or hard terminal.
    * outside: external participant.
    * mobile: mobile number.
    * telephone: telephone number. This field is reserved.
    * ideahub: IdeaHub.
  --attendees.[N].uniqueType
    optional    integer    body    The unique venue ID within the enterprise, 0 indicates ordinary participants, 1 indicates the only venue within the enterprise; uniqueType is 1, and type must be specified as customnumber
  --attendees.[N].userUUID
    optional    string    body    Participant UUID.
  --auxAddress
    optional    string    body    Live broadcast address of the presentation. The value can contain up to 255 characters. This parameter is valid only when recordType is set to 2 or 3.
  --concurrentParticipants
    optional    integer    body    Maximum number of participants in the meeting.
    * 0: unlimited.
    * Other values: Maximum number of participants.
  --confConfigInfo.allowGuestStartConf
    optional    boolean    body    Whether to allow guests to start the meeting. This parameter is valid only for meetings with random IDs.
    * true: Guests can start the meeting.
    * false: Guests cannot start the meeting
  --confConfigInfo.callInRestriction
    optional    integer    body    Participants who can join the meeting.
    * 0: everyone.
    * 2: enterprise users.
    * 3: invited users.
  --confConfigInfo.enableWaitingRoom
    optional    boolean    body    Whether to enable the waiting room (valid only for RTC enterprises).
    * true: enable.
    * false: disable.
  --confConfigInfo.guestPwd
    optional    string    body    Guest password, which contains 4 to 16 digits.
  --confConfigInfo.isAutoMute
    optional    boolean    body    Whether to mute the soft client of a guest when the guest joins the meeting. The default value is defined in the enterprise-level configuration.
    * true: Mute the guest automatically.
    * false: Do not mute the guest automatically.
  --confConfigInfo.isGuestCameraOn
    optional    boolean    body    Whether to enable the camera when a guest joins a conference.
    * true：enable
    * false：disable
  --confConfigInfo.isGuestFreePwd
    optional    boolean    body    Whether guests can join the meeting without the guest password. This parameter is valid only for meetings with random IDs.
    * true: Guests can join the meeting without the guest password.
    * false: Guests can only join the meeting using the guest password.
  --confConfigInfo.isHardTerminalAutoMute
    optional    boolean    body    Whether to mute the hard terminal of a guest when the guest joins the meeting. The default value is defined in the enterprise-level configuration.
    * true: Mute the guest automatically.
    * false: Do not mute the guest automatically.
  --confConfigInfo.isHostCameraOn
    optional    boolean    body    Whether to enable the camera when the moderator joins the conference.
    * true：enable
    * false：disable
  --confConfigInfo.isSendCalendar
    optional    boolean    body    Whether to send calendar emails. The default value is defined in the enterprise-level configuration.
    * true: Send calendar emails.
    * false: Do not send calendar emails.
  --confConfigInfo.isSendNotify
    optional    boolean    body    Whether to send emails. The default value is defined in the enterprise-level configuration.
    * true: Send emails.
    * false: Do not send emails.
  --confConfigInfo.isSendSms
    optional    boolean    body    Whether to send SMS notifications. The default value is defined in the enterprise-level configuration.
    * true: Send SMS notifications.
    * false: Do not send SMS notifications.
    > Only enterprises using commercial editions can send SMS notifications. For free enterprises, SMS notifications will not be sent even if isSendSms is set to true.
  --confConfigInfo.prolongLength
    optional    integer    body    Duration for automatically extending a meeting. The recommended value range is 0–60.
    * 0: The meeting automatically ends when the end time arrives and is not extended.
    * Other values: The meeting is extended by the specified duration.
    > The meeting end time is calculated based on the meeting duration. For example, a two-hour meeting starts at 9:00 and ends at 11:00. If participants join the meeting at 8:00, the meeting automatically ends at 10:00.
  --confConfigInfo.vmrIDType
    optional    integer    body    Type of the ID of the cloud meeting room meeting.
    * 0: fixed ID.
    * 1: random ID.
  --confResType
    optional    integer    body    Meeting resource type, This parameter cannot be modified after creation:
    * 0: Concurrent
    * 1: Cloud Meeting Room
    * 2: Webinars
    * 3: Reserved mode, not yet open
  --cycleParams.cycle
    optional    string    body    Period type. The options are as follows:
    * Day
    * Week
    * Month
  --cycleParams.endDate
    optional    string    body    End date of a recurring meeting series, in the format of YYYY-MM-DD.
    * The interval between the start date and end date cannot exceed one year.
    * Up to 50 meetings are allowed between the start date and end date. If there are more than 50 meetings, Huawei Cloud Meeting Management Platform automatically adjusts the end date.
  --cycleParams.interval
    optional    integer    body    * If cycle is set to Day, the recurring meeting is held at an interval of the specified number of days. The value ranges from 1 to 15.
    * If cycle is set to Week, the recurring meeting is held at an interval of the specified number of weeks. The value ranges from 1 to 5.
    * If cycle is set to Month, the recurring meeting is held at an interval of the specified number of months. The value ranges from 1 to 3.
  --cycleParams.point.[N]
    optional    array<integer>    body    Point for holding the recurring meeting. This parameter is valid only when cycle is set to Week or Month.
    * If cycle is set to Week and point is set to 1 and 3, the meeting is held on Monday and Wednesday. If point is set to 0, the meeting is held on Sunday.
    * If cycle is set to Month and point is set to 12 and 20, the meeting is held on the twelfth and twentieth day of each month. The point value ranges from 1 to 31. If the specified day does not exist in a month, the meeting is held at the end of the month.
  --cycleParams.preRemindDays
    optional    integer    body    - You can specify the number (N) of days in advance for sending a meeting notification. The user who schedules the meeting series receives a notification of all recurring meetings. All participants receive a meeting notification (including the calendar) N days before the start time of each recurring meeting.
    _ The value of N is automatically adjusted based on interval. If recurring meetings are held every two days, the value of N is automatically changed to 2. If recurring meetings are held on Monday and Tuesday every two weeks, the value of N is automatically changed to 14. The daylight saving time (DST) is not considered.
    - The value ranges from 0 to 30.
    default: 1.
  --cycleParams.startDate
    optional    string    body    Start date of a recurring meeting series, in the format of YYYY-MM-DD.
    The start date cannot be earlier than the current date.
    > The date should match the time zone specified by timeZoneID. It is not the date of the UTC time.
  --encryptMode
    optional    integer    body    Meeting media encryption mode. The default value is defined in the enterprise-level configuration.
    * 0: adaptive encryption.
    * 1: forced encryption.
    * 2: not encrypted.
  --groupuri
    optional    string    body    Temporary group ID used when an instant meeting is created on the client. This parameter is carried in the conference-info header or when other participants are invited. The value can contain up to 31 characters.
  --isAutoRecord
    optional    integer    body    Whether to automatically start recording for the meeting. This parameter is valid only when recordType is set to 2 or 3. Default value: 0.
    * 0: The recording is not automatically started.
    * 1: The recording is automatically started.
  --language
    optional    string    body    Default meeting language. The default value is defined by the Huawei Cloud Meeting server.
    Languages supported by Huawei Cloud Meeting Management Platform are transmitted as specified in the RFC 3066 common.
    * zh-CN: simplified Chinese.
    * en-US: simplified Chinese.
  --length
    optional    integer    body    Meeting duration, in minutes. Value range: 15 to 1440. Default value: 30.
  --liveAddress
    optional    string    body    Live broadcast address of the video. The value can contain up to 255 characters. This parameter is valid only when recordType is set to 2 or 3.
  --recordAuthType
    optional    integer    body    Recording authentication mode. This parameter is valid only when recordType is set to 2 or 3.
    * 0: Users who obtain the link of the recording can watch or download the recording.
    * 1: Only enterprise users can watch or download the recording.
    * 2: Only meeting participants can view and download the recording.
  --recordAuxStream
    optional    integer    body    Whether to record the presentation. This parameter is valid only when recordType is set to 2 or 3.
    * 0: Do not record the presentation.
    * 1: Record the presentation.
  --recordType
    optional    integer    body    Recording type. Default value: 0.
    * 0: no recording.
    * 1: live broadcast.
    * 2: recording.
    * 3: live broadcast and recording.
  --startTime
    optional    string    body    UTC time when the meeting starts.
    > If you do not specify this parameter when scheduling a meeting, the meeting will start immediately.
    > The time is the UTC±00:00 time.
    Format: yyyy-MM-dd HH:mm.
  --subject
    optional    string    body    Meeting topic. The value can contain up to 128 characters.
  --supportSimultaneousInterpretation
    optional    boolean    body    Whether to support simultaneous interpretation.Default value is false.
    * true: Support simultaneous interpretation.
    * false: Do not support simultaneous interpretation.
  --timeZoneID
    optional    string    body    Meeting time zone in meeting notifications. For details, see [[Time zone mapping](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0110.html#ZH-CN_TOPIC_0212714472__table137407441463)].
    > For example, if timeZoneID is set to 26, the time in the meeting notification sent by Huawei Cloud Meeting is Tue, Nov 11, 2021 00:00 - 02:00 (GMT) Greenwich Mean Time:Dublin, Edinburgh, Lisbon, London.
    > If the notification of a non-recurring meeting is sent by a third-party system, leave this parameter blank.
  --vmrFlag
    optional    integer    body    Whether to use a cloud meeting room or personal meeting ID to hold the scheduled meeting.
    * 0: Do not use any cloud meeting room.
    * 1: Use a cloud meeting room or personal meeting ID.
    Default value: 0.
  --vmrID
    optional    string    body    ID of the cloud meeting room bound to the account that creates the meeting.
    Obtain the value by calling the API for [[Querying Cloud Meeting Rooms by Page and the Personal Meeting ID as a Common User.](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_1106.html)]
    > * Use the value of id returned by the preceding query API, not the value of vmrId.
    > * When creating a meeting using a personal meeting ID, set vmrMode to 0. When creating a meeting using a cloud meeting room, set vmrMode to 1.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Meeting UpdateRecurringMeeting --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Meeting UpdateRecurringMeeting --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "attendees": [
      {
        "accountId": "string",
        "address": "string",
        "appId": "string",
        "deptName": "string",
        "deptUUID": "string",
        "email": "string",
        "isAutoInvite": 0,
        "isMute": 0,
        "name": "string",
        "phone": "string",
        "phone2": "string",
        "phone3": "string",
        "role": 0,
        "sms": "string",
        "type": "string",
        "uniqueType": 0,
        "userUUID": "string"
      }
    ],
    "auxAddress": "string",
    "concurrentParticipants": 0,
    "confConfigInfo": {
      "allowGuestStartConf": true,
      "callInRestriction": 0,
      "enableWaitingRoom": true,
      "guestPwd": "string",
      "isAutoMute": true,
      "isGuestCameraOn": true,
      "isGuestFreePwd": true,
      "isHardTerminalAutoMute": true,
      "isHostCameraOn": true,
      "isSendCalendar": true,
      "isSendNotify": true,
      "isSendSms": true,
      "prolongLength": 0,
      "vmrIDType": 0
    },
    "confResType": 0,
    "cycleParams": {
      "cycle": "string",
      "endDate": "string",
      "interval": 0,
      "point": [
        {}
      ],
      "preRemindDays": 0,
      "startDate": "string"
    },
    "encryptMode": 0,
    "groupuri": "string",
    "isAutoRecord": 0,
    "language": "string",
    "length": 0,
    "liveAddress": "string",
    "mediaTypes": "string",
    "recordAuthType": 0,
    "recordAuxStream": 0,
    "recordType": 0,
    "startTime": "string",
    "subject": "string",
    "supportSimultaneousInterpretation": true,
    "timeZoneID": "string",
    "vmrFlag": 0,
    "vmrID": "string"
  },
  "query": {
    "conferenceID": "value",
    "userUUID": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Meeting UpdateRecurringMeeting --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  [N].conferenceID
    string    Meeting ID. The value can contain up to 32 characters.
  [N].subject
    string    Meeting topic. The value can contain up to 128 characters.
  [N].size
    integer    Number of participants in the meeting.
  [N].timeZoneID
    string    Meeting time zone in meeting notifications. For details, see [[Time zone mapping](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0110.html#ZH-CN_TOPIC_0212714472__table137407441463)].
  [N].startTime
    string    Meeting start time, in the format of YYYY-MM-DD HH:MM.
  [N].endTime
    string    Meeting end time, in the format of YYYY-MM-DD HH:MM.
  [N].mediaTypes
    string    Media type of the meeting.
    The value consists of one or multiple enumerated values, which are separated by commas (,). The enumerated values are as follows:
    * Voice: voice.
    * Video: SD video.
    * HDVideo: HD video (This enumerated value and Video are mutually exclusive. If both values are specified, Huawei Cloud Meeting Management Platform uses Video).
    * Telepresence: telepresence (This enumerated value is mutually exclusive with HDVideo and Video. If all the three values are specified, Huawei Cloud Meeting Management Platform uses Telepresence. This value is reserved.)
    * Data: multimedia.
  [N].conferenceState
    string    Meeting state. Currently, only the Created and Schedule states are returned. If the meeting is in progress, the Created state is returned. Otherwise, the Schedule state is returned.
    * Schedule: The meeting is to be held.
    * Creating: The meeting is being created.
    * Created: The meeting has been created and is in progress.
    * Destroyed: The meeting has ended.
  [N].language
    string    Meeting language.
  [N].accessNumber
    string    Meeting access code.
  [N].passwordEntry.[N].conferenceRole
    string    Participant role in the meeting.
    * chair: meeting host.
    * general: meeting host.
  [N].passwordEntry.[N].password
    string    Password for a participant role, which is in plaintext mode.
  [N].userUUID
    string    UUID of the user who schedules the meeting.
  [N].scheduserName
    string    Account name of the user who schedules the meeting. The value can contain up to 96 characters.
  [N].conferenceType
    integer    * 0: ordinary meeting.
    * 2: recurring meeting.
  [N].confType
    string    Meeting type.
    * FUTURE
    * IMMEDIATELY
    * CYCLE
  [N].cycleParams.startDate
    string    Start date of a recurring meeting series, in the format of YYYY-MM-DD.
    The start date cannot be earlier than the current date.
    > The date should match the time zone specified by timeZoneID. It is not the date of the UTC time.
  [N].cycleParams.endDate
    string    End date of a recurring meeting series, in the format of YYYY-MM-DD.
    * The interval between the start date and end date cannot exceed one year.
    * Up to 50 meetings are allowed between the start date and end date. If there are more than 50 meetings, Huawei Cloud Meeting Management Platform automatically adjusts the end date.
  [N].cycleParams.cycle
    string    Period type. The options are as follows:
    * Day
    * Week
    * Month
  [N].cycleParams.interval
    integer    * If cycle is set to Day, the recurring meeting is held at an interval of the specified number of days. The value ranges from 1 to 15.
    * If cycle is set to Week, the recurring meeting is held at an interval of the specified number of weeks. The value ranges from 1 to 5.
    * If cycle is set to Month, the recurring meeting is held at an interval of the specified number of months. The value ranges from 1 to 3.
  [N].cycleParams.point.[N]
    array<integer>    Point for holding the recurring meeting. This parameter is valid only when cycle is set to Week or Month.
    * If cycle is set to Week and point is set to 1 and 3, the meeting is held on Monday and Wednesday. If point is set to 0, the meeting is held on Sunday.
    * If cycle is set to Month and point is set to 12 and 20, the meeting is held on the twelfth and twentieth day of each month. The point value ranges from 1 to 31. If the specified day does not exist in a month, the meeting is held at the end of the month.
  [N].cycleParams.preRemindDays
    integer    - You can specify the number (N) of days in advance for sending a meeting notification. The user who schedules the meeting series receives a notification of all recurring meetings. All participants receive a meeting notification (including the calendar) N days before the start time of each recurring meeting.
    _ The value of N is automatically adjusted based on interval. If recurring meetings are held every two days, the value of N is automatically changed to 2. If recurring meetings are held on Monday and Tuesday every two weeks, the value of N is automatically changed to 14. The daylight saving time (DST) is not considered.
    - The value ranges from 0 to 30.
    default: 1.
  [N].isAutoMute
    integer    Whether to mute participants automatically when they join the meeting.
    * 0: Do not mute participants automatically.
    * 1: Mute participants automatically.
  [N].isAutoRecord
    integer    Whether to enable recording automatically.
    * 0: Do not enable recording automatically.
    * 1: Enable recording automatically.
  [N].chairJoinUri
    string    Link for the host to join the meeting.
  [N].guestJoinUri
    string    Link for guests to join the meeting. The value can contain up to 1024 characters.
  [N].audienceJoinUri
    string    Webinar URL for attendees to join. The value can contain up to 1024 characters.
  [N].recordType
    integer    Recording type.
    * 0: no recording.
    * 1: live broadcast.
    * 2: recording.
    * 3: live broadcast and recording.
  [N].auxAddress
    string    Live broadcast address of the presentation.
  [N].liveAddress
    string    Live broadcast address of the video.
  [N].recordAuxStream
    integer    Whether to record the presentation.
     * 0: Whether to record the presentation.
     * 1: Record the presentation.
  [N].recordAuthType
    integer    Recording authentication mode. This parameter is valid only when recordType is set to 2 or 3.
     * 0: Users who obtain the link of the recording can watch or download the recording.
     * 1: Only enterprise users can watch or download the recording.
     * 2: Only meeting participants can view and download the recording.
  [N].liveUrl
    string    Live broadcast address. (This parameter is returned when a live broadcast room is configured.)
  [N].confConfigInfo.isSendNotify
    boolean    Whether to send emails. The default value is defined in the enterprise-level configuration.
    * true: Send emails.
    * false: Do not send emails.
  [N].confConfigInfo.isSendSms
    boolean    Whether to send SMS notifications. The default value is defined in the enterprise-level configuration.
    * true: Send SMS notifications.
    * false: Do not send SMS notifications.
    > Only enterprises using commercial editions can send SMS notifications. For free enterprises, SMS notifications will not be sent even if isSendSms is set to true.
  [N].confConfigInfo.isSendCalendar
    boolean    Whether to send calendar emails. The default value is defined in the enterprise-level configuration.
    * true: Send calendar emails.
    * false: Do not send calendar emails.
  [N].confConfigInfo.isAutoMute
    boolean    Whether to mute the soft client of a guest when the guest joins the meeting. The default value is defined in the enterprise-level configuration.
    * true: Mute the guest automatically.
    * false: Do not mute the guest automatically.
  [N].confConfigInfo.isHardTerminalAutoMute
    boolean    Whether to mute the hard terminal of a guest when the guest joins the meeting. The default value is defined in the enterprise-level configuration.
    * true: Mute the guest automatically.
    * false: Do not mute the guest automatically.
  [N].confConfigInfo.isGuestFreePwd
    boolean    Whether guests can join the meeting without the guest password. This parameter is valid only for meetings with random IDs.
    * true: Guests can join the meeting without the guest password.
    * false: Guests can only join the meeting using the guest password.
  [N].confConfigInfo.callInRestriction
    integer    Participants who can join the meeting.
    * 0: everyone.
    * 2: enterprise users.
    * 3: invited users.
  [N].confConfigInfo.allowGuestStartConf
    boolean    Whether to allow guests to start the meeting. This parameter is valid only for meetings with random IDs.
    * true: Guests can start the meeting.
    * false: Guests cannot start the meeting
  [N].confConfigInfo.guestPwd
    string    Guest password, which contains 4 to 16 digits.
  [N].confConfigInfo.vmrIDType
    integer    Type of the ID of the cloud meeting room meeting.
    * 0: fixed ID.
    * 1: random ID.
  [N].confConfigInfo.prolongLength
    integer    Duration for automatically extending a meeting. The recommended value range is 0–60.
    * 0: The meeting automatically ends when the end time arrives and is not extended.
    * Other values: The meeting is extended by the specified duration.
    > The meeting end time is calculated based on the meeting duration. For example, a two-hour meeting starts at 9:00 and ends at 11:00. If participants join the meeting at 8:00, the meeting automatically ends at 10:00.
  [N].confConfigInfo.enableWaitingRoom
    boolean    Whether to enable the waiting room (valid only for RTC enterprises).
    * true: enable.
    * false: disable.
  [N].confConfigInfo.isHostCameraOn
    boolean    Whether to enable the camera when the moderator joins the conference.
    * true：enable
    * false：disable
  [N].confConfigInfo.isGuestCameraOn
    boolean    Whether to enable the camera when a guest joins a conference.
    * true：enable
    * false：disable
  [N].vmrFlag
    integer    Whether to use a cloud meeting room to hold the scheduled meeting.
    * 0: Do not use any cloud meeting room.
    * 1: Use a cloud meeting room.
    The value of vmrConferenceID is used as the meeting ID displayed on the GUI. The conferenceID field is still used for meeting service operations such as querying meeting details, logging in to the meeting control system, and quickly joining a meeting.
  [N].isHasRecordFile
    boolean    Whether a historical meeting has a recording file.
    * true: The historical meeting has a recording file.
    * false: The historical meeting does not have a recording file.
    Default value: false.
  [N].vmrConferenceID
    string    Cloud meeting room ID. If vmrFlag is set to 1, this parameter cannot be empty.
  [N].confUUID
    string    Cloud meeting room ID. If vmrFlag is set to 1, this parameter cannot be empty.
    > * The UUID is returned only when an instant meeting is created. It will not be returned for a scheduled meeting.
    > * You can obtain the UUID of a historical meeting by calling the API for [[Querying the Historical Meeting List](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0051.html)].
  [N].partAttendeeInfo.[N].name
    string    Participant name or alias. The value can contain up to 96 characters.
  [N].partAttendeeInfo.[N].phone
    string    Phone number. (Both the SIP and tel number formats are supported.) The value can contain up to 127 characters. phone, email, or sms must be specified.
    > If type is set to telepresence and the device used to join the meeting is a triple-screen telepresence, set this parameter to the middle screen number. (This field is reserved for triple-screen telepresence.)
  [N].partAttendeeInfo.[N].phone2
    string    The value types are the same as those of the phone parameter. This field is reserved.
    > If type is set to telepresence and the device used to join the meeting is a triple-screen telepresence, set this parameter to the left screen number.
  [N].partAttendeeInfo.[N].phone3
    string    The value types are the same as those of the phone parameter. This field is reserved.
    > If type is set to telepresence and the device used to join the meeting is a triple-screen telepresence, set this parameter to the right screen number.
  [N].partAttendeeInfo.[N].type
    string    The default value is defined by the Huawei Cloud Meeting server. The enumerated values are as follows:
    * normal: soft client.
    * telepresence: telepresence. For uni-screen and triple-screen telepresence, use this value. This field is reserved.
    * terminal: meeting room or hard terminal.
    * outside: external participant.
    * mobile: mobile number.
    * telephone: telephone number. This field is reserved.
    * ideahub: ideahub.
  [N].partAttendeeInfo.[N].role
    integer    Participant role in the meeting. Default value: 0.
    * 0: common participant.
    * 1: meeting host.
  [N].partAttendeeInfo.[N].isMute
    integer    Whether to automatically mute a participant when the participant joins the meeting. This parameter is valid only when the participant is invited to an ongoing meeting.
    * 0: Do not mute participants automatically.
    * 1: Mute participants automatically.
    Default value: 0.
  [N].terminlCount
    integer    Number of hard terminals, such as IdeaHubs and TE30.
  [N].normalCount
    integer    Number of common terminals, such as PCs and mobile apps.
  [N].deptName
    string    Name of the enterprise that the user who schedules the meeting belongs to. The value can contain up to 96 characters.
  [N].vmrID
    string    Cloud meeting room ID.
  [N].role
    string    Participant role.
    * chair: host.
    * general: participant or panelist.
    * audience: attendee.
    > * Return only when querying meeting details.
    > * Returns the role of the querier itself.
  [N].webinar
    boolean    Whether the meeting is a webinar.
  [N].onlineAttendeeAmount
    integer    Number of current online participants. Including participants who are invited to the conference and who actively join the conference.
    > This parameter is returned only in the "[[Query Online Conference List] (https://support.huaweicloud.com/api-meeting/meeting_21_0025.html)](tag:hws) [[Query Online Conference List] (https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0025.html)](tag:hk)" interface.
  [N].multiStreamFlag
    integer    Whether the meeting is a multi-streaming video meeting.
    1: multi-streaming video meeting.
  [N].confMode
    string    Meeting type.
    * COMMON: common meeting.
    * RTC: RTC meeting.
  [N].scheduleVmr
    boolean    Whether the meeting is held in a cloud meeting room.
    * true: yes.
    * false: no.
  [N].concurrentParticipants
    integer    Maximum number of participants in the meeting.
  [N].supportSimultaneousInterpretation
    boolean    Whether to support simultaneous interpretation.
    * true: Support simultaneous interpretation.
    * false: Do not support simultaneous interpretation.
  [N].picDisplay.manualSet
    integer    Whether continuous presence is customized.
    * 0: no.
    * 1: yes.
  [N].picDisplay.imageType
    string    * Layout type. Options:
    * Single: single screen.
    * Two: two screens.
    * Three: three screens. Three-2: three screens-2. Three-3: three screens-3. Three-4: three screens-4.
    * Four: four screens. Four-2: four screens-2. Four-3: four screens-3.
    * Five: five screens. Five-2: five screens-2.
    * Six: six screens. Six-2: six screens-2. Six-3: six screens-3. Six-4: six screens-4. Six-5: six screens-5.
    * Seven: seven screens. Seven-2: seven screens-2. Seven-3: seven screens-3. Seven-4: seven screens-4.
    * Eight: eight screens. Eight-2: eight screens-2. Eight-3: eight screens-3. Eight-4: eight screens-4.
    * Nine: nine screens.
    * Ten: 10 screens. Ten-2: 10 screens-2. Ten-3: 10 screens-3. Ten-4: 10 screens-4. Ten-5: 10 screens-5. Ten-6: 10 screens-6.
    * Thirteen: 13 screens. Thirteen-2: 13 screens-2. Thirteen-3: 13 screens-3. Thirteen-4: 13 screens-4. Thirteen-5: 13 screens-5. ThirteenR: 13 screens-R. ThirteenM: 13 screens-M.
    * Sixteen: 16 screens.
    * Seventeen: 17 screens.
    * Twenty-Five: 25 screens.Custom: custom continuous presence.
  [N].picDisplay.subscriberInPics.[N].index
    integer    Number of each screen in continuous presence. The number starts from 1.
  [N].picDisplay.subscriberInPics.[N].id.[N]
    array<string>    Session ID of each screen (callNumber).
  [N].picDisplay.subscriberInPics.[N].share
    integer    Whether the presentation is used. Options:
    * 0: no.
    * 1: yes.
  [N].picDisplay.switchTime
    integer    Interval for displaying participants in turn, in seconds. This parameter is valid only when a screen contains multiple video sources.
  [N].picDisplay.picLayoutInfo.x
    integer    Number of horizontal screens.
  [N].picDisplay.picLayoutInfo.y
    integer    Number of vertical screens.
  [N].picDisplay.picLayoutInfo.subPicLayoutInfoList.[N].id
    integer    Screen index.
  [N].picDisplay.picLayoutInfo.subPicLayoutInfoList.[N].left
    integer    Screen index from left to right.
  [N].picDisplay.picLayoutInfo.subPicLayoutInfoList.[N].top
    integer    Screen index from top to bottom.
  [N].picDisplay.picLayoutInfo.subPicLayoutInfoList.[N].xSize
    integer    Horizontal size of the screen.
  [N].picDisplay.picLayoutInfo.subPicLayoutInfoList.[N].ySize
    integer    Vertical size of the screen.
  [N].subConfs.[N].cycleSubConfID
    string    UUID of a recurring meeting.
  [N].subConfs.[N].conferenceID
    string    Meeting ID, which contains up to 32 characters.
  [N].subConfs.[N].mediaType
    string    Media type of the meeting. The value consists of one or multiple enumerated values, which are separated by commas (,). The enumerated values are as follows:
    * Voice: voice.
    * Video: SD video.
    * HDVideo: HD video (This enumerated value and Video are mutually exclusive. If both values are specified, the system uses Video.)
    * Telepresence: telepresence. (This enumerated value is mutually exclusive with HDVideo and Video. If all the three values are specified, the system uses Telepresence.) This value is reserved.
    * Data: multimedia.
  [N].subConfs.[N].startTime
    string    Meeting start time (format: YYYY-MM-DD HH:MM).
  [N].subConfs.[N].endTime
    string    Meeting end time (format: YYYY-MM-DD HH:MM).
  [N].subConfs.[N].isAutoRecord
    integer    Whether recording is enabled automatically.
  [N].subConfs.[N].confConfigInfo.callInRestriction
    integer    Participants who can join the meeting.
    * 0: everyone.
    * 2: enterprise users.
    * 3: invited users.
  [N].subConfs.[N].confConfigInfo.audienceCallInRestriction
    integer    Participants who can join the webinar.
    * 0: everyone.
    * 2: enterprise users and invited users.
  [N].subConfs.[N].confConfigInfo.allowGuestStartConf
    boolean    Whether to allow guests to start the meeting. (This parameter is valid only for meetings with random IDs.)
    * true: Guests can start the meeting.
    * false: Guests cannot start the meeting.
  [N].subConfs.[N].confConfigInfo.enableWaitingRoom
    boolean    Whether the waiting room is enabled.
  [N].subConfs.[N].confConfigInfo.showAudienceCountInfo.showAudienceMode
    integer    Rule of displaying the number of attendees. The server calculates and delivers the number of attendees to clients.
    * 0: Do not display the number of participants.
    * 1: Multiply the number (N) of online or online and offline attendees. You can configure a multiplier X and attendee quantity base Y. Displayed number of attendees = N x X + Y. X can be accurate to one decimal place. If the value of N x X is not an integer, round it down. X ranges from 1 to 10, and Y ranges from 0 to 10,000.
  [N].subConfs.[N].confConfigInfo.showAudienceCountInfo.baseAudienceCount
    integer    Attendee quantity base, ranging from 0 to 10,000.
  [N].subConfs.[N].confConfigInfo.showAudienceCountInfo.multiple
    number    Multiplier, ranging from 1 to 10. The value can be accurate to one decimal place.
  [N].subConfs.[N].recordAuthType
    integer    Recording authentication mode. This parameter is valid only when recordType is set to 2 or 3.
    * 0: Users who obtain the link of the recording can watch or download the recording.
    * 1: Only enterprise users can watch or download the recording.
    * 2: Only meeting participants can view and download the recording.
  [N].subConfs.[N].description
    string    Meeting description, which contains up to 200 characters.
  [N].cycleSubConfID
    string    UUID of the first recurring meeting.
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "accessNumber": "+86571123456789",
    "autoSimultaneousInterpretation": true,
    "chairJoinUri": "https://100.95.188.184:443/#/j/987495910/1c7b5fecd508f38a658342016eddec8e0a06a18756504990",
    "confConfigInfo": {
      "allowGuestStartConf": true,
      "audienceCallInRestriction": 0,
      "callInRestriction": 0,
      "dispatchMode": "AUTO_DISPATCH",
      "enableWaitingRoom": false,
      "inviteMode": "AUTO_INVITE",
      "isAutoMute": false,
      "isGuestFreePwd": false,
      "isHardTerminalAutoMute": false,
      "isSendCalendar": true,
      "isSendNotify": true,
      "isSendSms": true,
      "prolongLength": 15,
      "vmrIDType": 1
    },
    "confMode": "RTC",
    "confType": "CYCLE",
    "conferenceID": "987495910",
    "conferenceState": "Schedule",
    "conferenceType": 2,
    "cycleParams": {
      "cycle": "Day",
      "cycleCount": 0,
      "endDate": "2021-09-02",
      "interval": 1,
      "point": null,
      "preRemindDays": 1,
      "startDate": "2021-08-31"
    },
    "deptName": "Suzhou Branch",
    "endTime": "2021-08-31 05:00",
    "guestJoinUri": "https://100.95.188.184:443/#/j/987495910/eba008cf9514b1d4099c02646ad166e4276611bf988c935f",
    "isAutoMute": 0,
    "isAutoRecord": 0,
    "isHasRecordFile": false,
    "language": "zh-CN",
    "mediaTypes": "Data,Voice,HDVideo",
    "multiStreamFlag": 1,
    "normalCount": 1,
    "partAttendeeInfo": [
      {
        "hidePhone": false,
        "isMute": 0,
        "isNotOverlayPidName": false,
        "name": "Suzhou Branch",
        "phone": "+991116006724",
        "role": 0,
        "stickyThread": 0,
        "stickyThreadPriority": 0,
        "type": "normal"
      }
    ],
    "passwordEntry": [
      {
        "conferenceRole": "chair",
        "password": "311588"
      },
      {
        "conferenceRole": "general",
        "password": "926705"
      }
    ],
    "recordAuxStream": 1,
    "recordType": 2,
    "scheduleVmr": false,
    "scheduserName": "Mr.Wang",
    "size": 1,
    "startTime": "2021-08-31 03:00",
    "subConfs": [
      {
        "confConfigInfo": {
          "allowGuestStartConf": true,
          "audienceCallInRestriction": 0,
          "callInRestriction": 0,
          "enableWaitingRoom": false
        },
        "conferenceID": "987495910",
        "cycleSubConfID": "04eb5acd0a0511ec8546359413178027",
        "endTime": "2021-08-31 05:00",
        "isAutoRecord": 0,
        "mediaType": "Data,Voice,HDVideo",
        "recordAuthType": 2,
        "startTime": "2021-08-31 03:00"
      },
      {
        "confConfigInfo": {
          "allowGuestStartConf": true,
          "audienceCallInRestriction": 0,
          "callInRestriction": 0,
          "enableWaitingRoom": false
        },
        "conferenceID": "987495910",
        "cycleSubConfID": "04eb5ace0a0511ec854667fcfbf3d9a9",
        "endTime": "2021-09-01 05:00",
        "isAutoRecord": 0,
        "mediaType": "Data,Voice,HDVideo",
        "recordAuthType": 2,
        "startTime": "2021-09-01 03:00"
      },
      {
        "confConfigInfo": {
          "allowGuestStartConf": true,
          "audienceCallInRestriction": 0,
          "callInRestriction": 0,
          "enableWaitingRoom": false
        },
        "conferenceID": "987495910",
        "cycleSubConfID": "04eb5acf0a0511ec8546af67b885435e",
        "endTime": "2021-09-02 05:00",
        "isAutoRecord": 0,
        "mediaType": "Data,Voice,HDVideo",
        "recordAuthType": 2,
        "startTime": "2021-09-02 03:00"
      }
    ],
    "subject": "R \u0026 D regular meeting",
    "supportSimultaneousInterpretation": false,
    "terminlCount": 0,
    "timeZoneID": "56",
    "userUUID": "fe235be7aa6045b98a33f27b365cbca9",
    "vmrFlag": 0,
    "webinar": false
  }
]
```
### Error response example (HTTP 401)

```json
{
  "error_code": "MMC.118000001",
  "error_msg": "USER_TOKEN_AUTH_FAILED"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "MMC.11070003",
  "error_msg": "CONF_EXCEPTION"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
