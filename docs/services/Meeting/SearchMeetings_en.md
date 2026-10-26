# SearchMeetings

* This API is used to query all meetings in the management domain of an administrator or query all meetings managed by a common user. If no query parameter is carried, ongoing meetings and meeting that have not started are queried by default.
* You can query only ongoing and upcoming meetings. For details about how to query historical meetings, see [[Querying the Historical Meeting List](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0051.html)].


- Service: Meeting (Meeting)
- API Version: v1
- Request: `GET /v1/mmc/management/conferences`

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
  --limit
    optional    integer    query    Number of records to return. The default value is 20 and the maximum value is 500, which is defined by the Huawei Cloud Meeting server.
  --offset
    optional    integer    query    Record index to return. The value must be greater than or equal to 0. Default value: 0.
  --queryAll
    optional    boolean    query    Whether to query meeting records of all users in your enterprise.
    This parameter is valid only when the login account is an enterprise administrator account.
    If the value is set to true, the userUUID parameter is invalid.
    Default value: false.
  --queryConfMode
    optional    string    query    * ADAY: Records of the previous day will be queried.
    * AWEEK: Records of the previous week will be queried.
    * AMONTH: Records of the previous month will be queried.
    * ALL: All the records will be queried.
  --searchKey
    optional    string    query    Keyword string used for query. The value can contain 1 to 128 characters.
  --sortType
    optional    string    query    * ASC_StartTIME: Records are sorted by start time in ascending order.
    * DSC_StartTIME: Records are sorted by start time in descending order.
  --userUUID
    optional    string    query    UUID of users who have scheduled meetings. Only administrators have the permissions to query the UUID of all users in the same enterprise. Other users can only query their own UUID.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Meeting SearchMeetings --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Meeting SearchMeetings --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "limit": 1,
    "offset": 1,
    "queryAll": true,
    "queryConfMode": "value",
    "searchKey": "value",
    "sortType": "value",
    "userUUID": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Meeting SearchMeetings --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  offset
    integer    Record index.
  limit
    integer    Number of records on each page.
  count
    integer    Total number of records.
  data.[N].conferenceID
    string    Meeting ID. The value can contain up to 32 characters.
  data.[N].subject
    string    Meeting topic. The value can contain up to 128 characters.
  data.[N].size
    integer    Number of participants in the meeting.
  data.[N].timeZoneID
    string    Meeting time zone in meeting notifications. For details, see [[Time zone mapping](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0110.html#ZH-CN_TOPIC_0212714472__table137407441463)].
  data.[N].startTime
    string    Meeting start time, in the format of YYYY-MM-DD HH:MM.
  data.[N].endTime
    string    Meeting end time, in the format of YYYY-MM-DD HH:MM.
  data.[N].mediaTypes
    string    Media type of the meeting.
    The value consists of one or multiple enumerated values, which are separated by commas (,). The enumerated values are as follows:
    * Voice: voice.
    * Video: SD video.
    * HDVideo: HD video (This enumerated value and Video are mutually exclusive. If both values are specified, Huawei Cloud Meeting Management Platform uses Video).
    * Telepresence: telepresence (This enumerated value is mutually exclusive with HDVideo and Video. If all the three values are specified, Huawei Cloud Meeting Management Platform uses Telepresence. This value is reserved.)
    * Data: multimedia.
  data.[N].conferenceState
    string    Meeting state. Currently, only the Created and Schedule states are returned. If the meeting is in progress, the Created state is returned. Otherwise, the Schedule state is returned.
    * Schedule: The meeting is to be held.
    * Creating: The meeting is being created.
    * Created: The meeting has been created and is in progress.
    * Destroyed: The meeting has ended.
  data.[N].language
    string    Meeting language.
  data.[N].accessNumber
    string    Meeting access code.
  data.[N].passwordEntry.[N].conferenceRole
    string    Participant role in the meeting.
    * chair: meeting host.
    * general: meeting host.
  data.[N].passwordEntry.[N].password
    string    Password for a participant role, which is in plaintext mode.
  data.[N].userUUID
    string    UUID of the user who schedules the meeting.
  data.[N].scheduserName
    string    Account name of the user who schedules the meeting. The value can contain up to 96 characters.
  data.[N].conferenceType
    integer    * 0: ordinary meeting.
    * 2: recurring meeting.
  data.[N].confType
    string    Meeting type.
    * FUTURE
    * IMMEDIATELY
    * CYCLE
  data.[N].cycleParams.startDate
    string    Start date of a recurring meeting series, in the format of YYYY-MM-DD.
    The start date cannot be earlier than the current date.
    > The date should match the time zone specified by timeZoneID. It is not the date of the UTC time.
  data.[N].cycleParams.endDate
    string    End date of a recurring meeting series, in the format of YYYY-MM-DD.
    * The interval between the start date and end date cannot exceed one year.
    * Up to 50 meetings are allowed between the start date and end date. If there are more than 50 meetings, Huawei Cloud Meeting Management Platform automatically adjusts the end date.
  data.[N].cycleParams.cycle
    string    Period type. The options are as follows:
    * Day
    * Week
    * Month
  data.[N].cycleParams.interval
    integer    * If cycle is set to Day, the recurring meeting is held at an interval of the specified number of days. The value ranges from 1 to 15.
    * If cycle is set to Week, the recurring meeting is held at an interval of the specified number of weeks. The value ranges from 1 to 5.
    * If cycle is set to Month, the recurring meeting is held at an interval of the specified number of months. The value ranges from 1 to 3.
  data.[N].cycleParams.point.[N]
    array<integer>    Point for holding the recurring meeting. This parameter is valid only when cycle is set to Week or Month.
    * If cycle is set to Week and point is set to 1 and 3, the meeting is held on Monday and Wednesday. If point is set to 0, the meeting is held on Sunday.
    * If cycle is set to Month and point is set to 12 and 20, the meeting is held on the twelfth and twentieth day of each month. The point value ranges from 1 to 31. If the specified day does not exist in a month, the meeting is held at the end of the month.
  data.[N].cycleParams.preRemindDays
    integer    - You can specify the number (N) of days in advance for sending a meeting notification. The user who schedules the meeting series receives a notification of all recurring meetings. All participants receive a meeting notification (including the calendar) N days before the start time of each recurring meeting.
    _ The value of N is automatically adjusted based on interval. If recurring meetings are held every two days, the value of N is automatically changed to 2. If recurring meetings are held on Monday and Tuesday every two weeks, the value of N is automatically changed to 14. The daylight saving time (DST) is not considered.
    - The value ranges from 0 to 30.
    default: 1.
  data.[N].isAutoMute
    integer    Whether to mute participants automatically when they join the meeting.
    * 0: Do not mute participants automatically.
    * 1: Mute participants automatically.
  data.[N].isAutoRecord
    integer    Whether to enable recording automatically.
    * 0: Do not enable recording automatically.
    * 1: Enable recording automatically.
  data.[N].chairJoinUri
    string    Link for the host to join the meeting.
  data.[N].guestJoinUri
    string    Link for guests to join the meeting. The value can contain up to 1024 characters.
  data.[N].audienceJoinUri
    string    Webinar URL for attendees to join. The value can contain up to 1024 characters.
  data.[N].recordType
    integer    Recording type.
    * 0: no recording.
    * 1: live broadcast.
    * 2: recording.
    * 3: live broadcast and recording.
  data.[N].auxAddress
    string    Live broadcast address of the presentation.
  data.[N].liveAddress
    string    Live broadcast address of the video.
  data.[N].recordAuxStream
    integer    Whether to record the presentation.
     * 0: Whether to record the presentation.
     * 1: Record the presentation.
  data.[N].recordAuthType
    integer    Recording authentication mode. This parameter is valid only when recordType is set to 2 or 3.
     * 0: Users who obtain the link of the recording can watch or download the recording.
     * 1: Only enterprise users can watch or download the recording.
     * 2: Only meeting participants can view and download the recording.
  data.[N].liveUrl
    string    Live broadcast address. (This parameter is returned when a live broadcast room is configured.)
  data.[N].confConfigInfo.isSendNotify
    boolean    Whether to send emails. The default value is defined in the enterprise-level configuration.
    * true: Send emails.
    * false: Do not send emails.
  data.[N].confConfigInfo.isSendSms
    boolean    Whether to send SMS notifications. The default value is defined in the enterprise-level configuration.
    * true: Send SMS notifications.
    * false: Do not send SMS notifications.
    > Only enterprises using commercial editions can send SMS notifications. For free enterprises, SMS notifications will not be sent even if isSendSms is set to true.
  data.[N].confConfigInfo.isSendCalendar
    boolean    Whether to send calendar emails. The default value is defined in the enterprise-level configuration.
    * true: Send calendar emails.
    * false: Do not send calendar emails.
  data.[N].confConfigInfo.isAutoMute
    boolean    Whether to mute the soft client of a guest when the guest joins the meeting. The default value is defined in the enterprise-level configuration.
    * true: Mute the guest automatically.
    * false: Do not mute the guest automatically.
  data.[N].confConfigInfo.isHardTerminalAutoMute
    boolean    Whether to mute the hard terminal of a guest when the guest joins the meeting. The default value is defined in the enterprise-level configuration.
    * true: Mute the guest automatically.
    * false: Do not mute the guest automatically.
  data.[N].confConfigInfo.isGuestFreePwd
    boolean    Whether guests can join the meeting without the guest password. This parameter is valid only for meetings with random IDs.
    * true: Guests can join the meeting without the guest password.
    * false: Guests can only join the meeting using the guest password.
  data.[N].confConfigInfo.callInRestriction
    integer    Participants who can join the meeting.
    * 0: everyone.
    * 2: enterprise users.
    * 3: invited users.
  data.[N].confConfigInfo.allowGuestStartConf
    boolean    Whether to allow guests to start the meeting. This parameter is valid only for meetings with random IDs.
    * true: Guests can start the meeting.
    * false: Guests cannot start the meeting
  data.[N].confConfigInfo.guestPwd
    string    Guest password, which contains 4 to 16 digits.
  data.[N].confConfigInfo.vmrIDType
    integer    Type of the ID of the cloud meeting room meeting.
    * 0: fixed ID.
    * 1: random ID.
  data.[N].confConfigInfo.prolongLength
    integer    Duration for automatically extending a meeting. The recommended value range is 0–60.
    * 0: The meeting automatically ends when the end time arrives and is not extended.
    * Other values: The meeting is extended by the specified duration.
    > The meeting end time is calculated based on the meeting duration. For example, a two-hour meeting starts at 9:00 and ends at 11:00. If participants join the meeting at 8:00, the meeting automatically ends at 10:00.
  data.[N].confConfigInfo.enableWaitingRoom
    boolean    Whether to enable the waiting room (valid only for RTC enterprises).
    * true: enable.
    * false: disable.
  data.[N].confConfigInfo.isHostCameraOn
    boolean    Whether to enable the camera when the moderator joins the conference.
    * true：enable
    * false：disable
  data.[N].confConfigInfo.isGuestCameraOn
    boolean    Whether to enable the camera when a guest joins a conference.
    * true：enable
    * false：disable
  data.[N].vmrFlag
    integer    Whether to use a cloud meeting room to hold the scheduled meeting.
    * 0: Do not use any cloud meeting room.
    * 1: Use a cloud meeting room.
    The value of vmrConferenceID is used as the meeting ID displayed on the GUI. The conferenceID field is still used for meeting service operations such as querying meeting details, logging in to the meeting control system, and quickly joining a meeting.
  data.[N].isHasRecordFile
    boolean    Whether a historical meeting has a recording file.
    * true: The historical meeting has a recording file.
    * false: The historical meeting does not have a recording file.
    Default value: false.
  data.[N].vmrConferenceID
    string    Cloud meeting room ID. If vmrFlag is set to 1, this parameter cannot be empty.
  data.[N].confUUID
    string    Cloud meeting room ID. If vmrFlag is set to 1, this parameter cannot be empty.
    > * The UUID is returned only when an instant meeting is created. It will not be returned for a scheduled meeting.
    > * You can obtain the UUID of a historical meeting by calling the API for [[Querying the Historical Meeting List](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0051.html)].
  data.[N].partAttendeeInfo.[N].name
    string    Participant name or alias. The value can contain up to 96 characters.
  data.[N].partAttendeeInfo.[N].phone
    string    Phone number. (Both the SIP and tel number formats are supported.) The value can contain up to 127 characters. phone, email, or sms must be specified.
    > If type is set to telepresence and the device used to join the meeting is a triple-screen telepresence, set this parameter to the middle screen number. (This field is reserved for triple-screen telepresence.)
  data.[N].partAttendeeInfo.[N].phone2
    string    The value types are the same as those of the phone parameter. This field is reserved.
    > If type is set to telepresence and the device used to join the meeting is a triple-screen telepresence, set this parameter to the left screen number.
  data.[N].partAttendeeInfo.[N].phone3
    string    The value types are the same as those of the phone parameter. This field is reserved.
    > If type is set to telepresence and the device used to join the meeting is a triple-screen telepresence, set this parameter to the right screen number.
  data.[N].partAttendeeInfo.[N].type
    string    The default value is defined by the Huawei Cloud Meeting server. The enumerated values are as follows:
    * normal: soft client.
    * telepresence: telepresence. For uni-screen and triple-screen telepresence, use this value. This field is reserved.
    * terminal: meeting room or hard terminal.
    * outside: external participant.
    * mobile: mobile number.
    * telephone: telephone number. This field is reserved.
    * ideahub: ideahub.
  data.[N].partAttendeeInfo.[N].role
    integer    Participant role in the meeting. Default value: 0.
    * 0: common participant.
    * 1: meeting host.
  data.[N].partAttendeeInfo.[N].isMute
    integer    Whether to automatically mute a participant when the participant joins the meeting. This parameter is valid only when the participant is invited to an ongoing meeting.
    * 0: Do not mute participants automatically.
    * 1: Mute participants automatically.
    Default value: 0.
  data.[N].terminlCount
    integer    Number of hard terminals, such as IdeaHubs and TE30.
  data.[N].normalCount
    integer    Number of common terminals, such as PCs and mobile apps.
  data.[N].deptName
    string    Name of the enterprise that the user who schedules the meeting belongs to. The value can contain up to 96 characters.
  data.[N].vmrID
    string    Cloud meeting room ID.
  data.[N].role
    string    Participant role.
    * chair: host.
    * general: participant or panelist.
    * audience: attendee.
    > * Return only when querying meeting details.
    > * Returns the role of the querier itself.
  data.[N].webinar
    boolean    Whether the meeting is a webinar.
  data.[N].onlineAttendeeAmount
    integer    Number of current online participants. Including participants who are invited to the conference and who actively join the conference.
    > This parameter is returned only in the "[[Query Online Conference List] (https://support.huaweicloud.com/api-meeting/meeting_21_0025.html)](tag:hws) [[Query Online Conference List] (https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0025.html)](tag:hk)" interface.
  data.[N].multiStreamFlag
    integer    Whether the meeting is a multi-streaming video meeting.
    1: multi-streaming video meeting.
  data.[N].confMode
    string    Meeting type.
    * COMMON: common meeting.
    * RTC: RTC meeting.
  data.[N].scheduleVmr
    boolean    Whether the meeting is held in a cloud meeting room.
    * true: yes.
    * false: no.
  data.[N].concurrentParticipants
    integer    Maximum number of participants in the meeting.
  data.[N].supportSimultaneousInterpretation
    boolean    Whether to support simultaneous interpretation.
    * true: Support simultaneous interpretation.
    * false: Do not support simultaneous interpretation.
  data.[N].picDisplay.manualSet
    integer    Whether continuous presence is customized.
    * 0: no.
    * 1: yes.
  data.[N].picDisplay.imageType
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
  data.[N].picDisplay.subscriberInPics.[N].index
    integer    Number of each screen in continuous presence. The number starts from 1.
  data.[N].picDisplay.subscriberInPics.[N].id.[N]
    array<string>    Session ID of each screen (callNumber).
  data.[N].picDisplay.subscriberInPics.[N].share
    integer    Whether the presentation is used. Options:
    * 0: no.
    * 1: yes.
  data.[N].picDisplay.switchTime
    integer    Interval for displaying participants in turn, in seconds. This parameter is valid only when a screen contains multiple video sources.
  data.[N].picDisplay.picLayoutInfo.x
    integer    Number of horizontal screens.
  data.[N].picDisplay.picLayoutInfo.y
    integer    Number of vertical screens.
  data.[N].picDisplay.picLayoutInfo.subPicLayoutInfoList.[N].id
    integer    Screen index.
  data.[N].picDisplay.picLayoutInfo.subPicLayoutInfoList.[N].left
    integer    Screen index from left to right.
  data.[N].picDisplay.picLayoutInfo.subPicLayoutInfoList.[N].top
    integer    Screen index from top to bottom.
  data.[N].picDisplay.picLayoutInfo.subPicLayoutInfoList.[N].xSize
    integer    Horizontal size of the screen.
  data.[N].picDisplay.picLayoutInfo.subPicLayoutInfoList.[N].ySize
    integer    Vertical size of the screen.
  data.[N].subConfs.[N].cycleSubConfID
    string    UUID of a recurring meeting.
  data.[N].subConfs.[N].conferenceID
    string    Meeting ID, which contains up to 32 characters.
  data.[N].subConfs.[N].mediaType
    string    Media type of the meeting. The value consists of one or multiple enumerated values, which are separated by commas (,). The enumerated values are as follows:
    * Voice: voice.
    * Video: SD video.
    * HDVideo: HD video (This enumerated value and Video are mutually exclusive. If both values are specified, the system uses Video.)
    * Telepresence: telepresence. (This enumerated value is mutually exclusive with HDVideo and Video. If all the three values are specified, the system uses Telepresence.) This value is reserved.
    * Data: multimedia.
  data.[N].subConfs.[N].startTime
    string    Meeting start time (format: YYYY-MM-DD HH:MM).
  data.[N].subConfs.[N].endTime
    string    Meeting end time (format: YYYY-MM-DD HH:MM).
  data.[N].subConfs.[N].isAutoRecord
    integer    Whether recording is enabled automatically.
  data.[N].subConfs.[N].confConfigInfo.callInRestriction
    integer    Participants who can join the meeting.
    * 0: everyone.
    * 2: enterprise users.
    * 3: invited users.
  data.[N].subConfs.[N].confConfigInfo.audienceCallInRestriction
    integer    Participants who can join the webinar.
    * 0: everyone.
    * 2: enterprise users and invited users.
  data.[N].subConfs.[N].confConfigInfo.allowGuestStartConf
    boolean    Whether to allow guests to start the meeting. (This parameter is valid only for meetings with random IDs.)
    * true: Guests can start the meeting.
    * false: Guests cannot start the meeting.
  data.[N].subConfs.[N].confConfigInfo.enableWaitingRoom
    boolean    Whether the waiting room is enabled.
  data.[N].subConfs.[N].confConfigInfo.showAudienceCountInfo.showAudienceMode
    integer    Rule of displaying the number of attendees. The server calculates and delivers the number of attendees to clients.
    * 0: Do not display the number of participants.
    * 1: Multiply the number (N) of online or online and offline attendees. You can configure a multiplier X and attendee quantity base Y. Displayed number of attendees = N x X + Y. X can be accurate to one decimal place. If the value of N x X is not an integer, round it down. X ranges from 1 to 10, and Y ranges from 0 to 10,000.
  data.[N].subConfs.[N].confConfigInfo.showAudienceCountInfo.baseAudienceCount
    integer    Attendee quantity base, ranging from 0 to 10,000.
  data.[N].subConfs.[N].confConfigInfo.showAudienceCountInfo.multiple
    number    Multiplier, ranging from 1 to 10. The value can be accurate to one decimal place.
  data.[N].subConfs.[N].recordAuthType
    integer    Recording authentication mode. This parameter is valid only when recordType is set to 2 or 3.
    * 0: Users who obtain the link of the recording can watch or download the recording.
    * 1: Only enterprise users can watch or download the recording.
    * 2: Only meeting participants can view and download the recording.
  data.[N].subConfs.[N].description
    string    Meeting description, which contains up to 200 characters.
  data.[N].cycleSubConfID
    string    UUID of the first recurring meeting.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 2,
  "data": [
    {
      "accessNumber": "+991117",
      "chairJoinUri": "https://bmeeting.huaweicloud.com/#/j/914692056/556672392954944000000000000000000000000000000000",
      "confConfigInfo": {
        "inviteMode": "AUTO_INVITE",
        "isAutoMute": "false",
        "isGuestFreePwd": "true",
        "isSendCalendar": "false",
        "isSendNotify": "false",
        "isSendSms": "false",
        "prolongLength": 15
      },
      "confType": "FUTURE",
      "confUUID": "870517df591311eaa7cd659f3b7af64a",
      "conferenceID": "914692056",
      "conferenceState": "Schedule",
      "conferenceType": 0,
      "deptName": "Enterprise collaborative cloud service project group",
      "endTime": "2020-02-27 09:00",
      "guestJoinUri": "https://bmeeting.huaweicloud.com/#/j/914692056",
      "isAutoMute": 1,
      "isAutoRecord": 0,
      "language": "zh-CN",
      "mediaTypes": "Data,Voice,HDVideo",
      "normalCount": 1,
      "partAttendeeInfo": [
        {
          "name": "Suzhou Branch",
          "phone": "+991116006724",
          "type": "normal"
        }
      ],
      "passwordEntry": [
        {
          "conferenceRole": "chair",
          "password": "156775"
        },
        {
          "conferenceRole": "general",
          "password": ""
        }
      ],
      "recordType": 0,
      "scheduserName": "Secretary Jin",
      "size": 1,
      "startTime": "2020-02-27 08:00",
      "subject": "Internal summary report",
      "terminlCount": 0,
      "timeZoneID": "56",
      "userUUID": "ff80808167ef1edf0167f339533d05a6",
      "vmrConferenceID": "912731059",
      "vmrFlag": 1,
      "vmrID": "ff80808167ef1edf0167f339533f05a8"
    },
    {
      "accessNumber": "+991117",
      "chairJoinUri": "https://bmeeting.huaweicloud.com/#/j/914691239/477372392954944000000000000000000000000000000000",
      "confConfigInfo": {
        "inviteMode": "AUTO_INVITE",
        "isAutoMute": "false",
        "isGuestFreePwd": "true",
        "isSendCalendar": "false",
        "isSendNotify": "false",
        "isSendSms": "false",
        "prolongLength": 15
      },
      "confType": "FUTURE",
      "confUUID": "870517df591311eaa7cd659f3b7af64a",
      "conferenceID": "914691239",
      "conferenceState": "Schedule",
      "conferenceType": 0,
      "deptName": "Enterprise collaborative cloud service project group",
      "endTime": "2020-02-28 09:30",
      "guestJoinUri": "https://bmeeting.huaweicloud.com/#/j/914691239",
      "isAutoMute": 1,
      "isAutoRecord": 0,
      "language": "zh-CN",
      "mediaTypes": "Data,Voice,HDVideo",
      "normalCount": 2,
      "partAttendeeInfo": [
        {
          "name": "Suzhou Branch",
          "phone": "+991116006724",
          "type": "normal"
        },
        {
          "name": "Hangzhou Branch",
          "phone": "+991116008874",
          "type": "normal"
        }
      ],
      "passwordEntry": [
        {
          "conferenceRole": "chair",
          "password": "156775"
        },
        {
          "conferenceRole": "general",
          "password": ""
        }
      ],
      "recordType": 0,
      "scheduserName": "Secretary Jin",
      "size": 1,
      "startTime": "2020-02-28 08:30",
      "subject": "Department wide communication meeting",
      "terminlCount": 0,
      "timeZoneID": "56",
      "userUUID": "ff80808167ef1edf0167f339533d05a6",
      "vmrConferenceID": "912731059",
      "vmrFlag": 1,
      "vmrID": "ff80808167ef1edf0167f339533f05a8"
    }
  ],
  "limit": 10,
  "offset": 0
}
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
