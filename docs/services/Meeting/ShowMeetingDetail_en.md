# ShowMeetingDetail

* This API is used to query details of all meetings in the management domain of an administrator or query details of all meetings managed by a common user.
* You can query only ongoing and upcoming meetings. For details about how to query details about a historical meeting, see [[Viewing Historical Meeting Details](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0052.html)].


- Service: Meeting (Meeting)
- API Version: v1
- Request: `GET /v1/mmc/management/conferences/confDetail`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Access-Token
    required    string    header    Token authentication. Use the value of accessToken in the response to the request for [[Authenticating an App ID](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0311.html)].
  --X-Authorization-Type
    optional    string    header    Whether the request is sent from a third-party portal.
  --X-Query-Type
    optional    string    header    This parameter is valid only when X-Type is set to 2. Default value: 0
    * 0: Query participants.
    * 1: Query terminals.
  --X-Site-Id
    optional    string    header    ID of the HCS Online site where the authentication is performed.
  --X-Type
    optional    string    header    * 0: Do not distinguish terminals and participants.
    * 1: Distinguish terminals and participants in pagination query. The query results are combined and returned.
    * 2: Query terminals and participants and return the query results separately.
    Default value: 0.
  --conferenceID
    required    string    query    Meeting ID.
  --limit
    optional    integer    query    Number of participant records to return. The default value is 20. This parameter is used to display the PageParticipant data by page.
  --offset
    optional    integer    query    Page index of the participant list to return. Default value: 0. This parameter is used to display the PageParticipant data by page.
  --searchKey
    optional    string    query    Keyword string used for query. The value can contain 1 to 128 characters.
  --userUUID
    optional    string    query    UUID of a user. This parameter must be carried during third-party authentication.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Meeting ShowMeetingDetail --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Meeting ShowMeetingDetail --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "conferenceID": "value",
    "limit": 1,
    "offset": 1,
    "searchKey": "value",
    "userUUID": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Meeting ShowMeetingDetail --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  conferenceData.conferenceID
    string    Meeting ID. The value can contain up to 32 characters.
  conferenceData.subject
    string    Meeting topic. The value can contain up to 128 characters.
  conferenceData.size
    integer    Number of participants in the meeting.
  conferenceData.timeZoneID
    string    Meeting time zone in meeting notifications. For details, see [[Time zone mapping](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0110.html#ZH-CN_TOPIC_0212714472__table137407441463)].
  conferenceData.startTime
    string    Meeting start time, in the format of YYYY-MM-DD HH:MM.
  conferenceData.endTime
    string    Meeting end time, in the format of YYYY-MM-DD HH:MM.
  conferenceData.mediaTypes
    string    Media type of the meeting.
    The value consists of one or multiple enumerated values, which are separated by commas (,). The enumerated values are as follows:
    * Voice: voice.
    * Video: SD video.
    * HDVideo: HD video (This enumerated value and Video are mutually exclusive. If both values are specified, Huawei Cloud Meeting Management Platform uses Video).
    * Telepresence: telepresence (This enumerated value is mutually exclusive with HDVideo and Video. If all the three values are specified, Huawei Cloud Meeting Management Platform uses Telepresence. This value is reserved.)
    * Data: multimedia.
  conferenceData.conferenceState
    string    Meeting state. Currently, only the Created and Schedule states are returned. If the meeting is in progress, the Created state is returned. Otherwise, the Schedule state is returned.
    * Schedule: The meeting is to be held.
    * Creating: The meeting is being created.
    * Created: The meeting has been created and is in progress.
    * Destroyed: The meeting has ended.
  conferenceData.language
    string    Meeting language.
  conferenceData.accessNumber
    string    Meeting access code.
  conferenceData.passwordEntry.[N].conferenceRole
    string    Participant role in the meeting.
    * chair: meeting host.
    * general: meeting host.
  conferenceData.passwordEntry.[N].password
    string    Password for a participant role, which is in plaintext mode.
  conferenceData.userUUID
    string    UUID of the user who schedules the meeting.
  conferenceData.scheduserName
    string    Account name of the user who schedules the meeting. The value can contain up to 96 characters.
  conferenceData.conferenceType
    integer    * 0: ordinary meeting.
    * 2: recurring meeting.
  conferenceData.confType
    string    Meeting type.
    * FUTURE
    * IMMEDIATELY
    * CYCLE
  conferenceData.cycleParams.startDate
    string    Start date of a recurring meeting series, in the format of YYYY-MM-DD.
    The start date cannot be earlier than the current date.
    > The date should match the time zone specified by timeZoneID. It is not the date of the UTC time.
  conferenceData.cycleParams.endDate
    string    End date of a recurring meeting series, in the format of YYYY-MM-DD.
    * The interval between the start date and end date cannot exceed one year.
    * Up to 50 meetings are allowed between the start date and end date. If there are more than 50 meetings, Huawei Cloud Meeting Management Platform automatically adjusts the end date.
  conferenceData.cycleParams.cycle
    string    Period type. The options are as follows:
    * Day
    * Week
    * Month
  conferenceData.cycleParams.interval
    integer    * If cycle is set to Day, the recurring meeting is held at an interval of the specified number of days. The value ranges from 1 to 15.
    * If cycle is set to Week, the recurring meeting is held at an interval of the specified number of weeks. The value ranges from 1 to 5.
    * If cycle is set to Month, the recurring meeting is held at an interval of the specified number of months. The value ranges from 1 to 3.
  conferenceData.cycleParams.point.[N]
    array<integer>    Point for holding the recurring meeting. This parameter is valid only when cycle is set to Week or Month.
    * If cycle is set to Week and point is set to 1 and 3, the meeting is held on Monday and Wednesday. If point is set to 0, the meeting is held on Sunday.
    * If cycle is set to Month and point is set to 12 and 20, the meeting is held on the twelfth and twentieth day of each month. The point value ranges from 1 to 31. If the specified day does not exist in a month, the meeting is held at the end of the month.
  conferenceData.cycleParams.preRemindDays
    integer    - You can specify the number (N) of days in advance for sending a meeting notification. The user who schedules the meeting series receives a notification of all recurring meetings. All participants receive a meeting notification (including the calendar) N days before the start time of each recurring meeting.
    _ The value of N is automatically adjusted based on interval. If recurring meetings are held every two days, the value of N is automatically changed to 2. If recurring meetings are held on Monday and Tuesday every two weeks, the value of N is automatically changed to 14. The daylight saving time (DST) is not considered.
    - The value ranges from 0 to 30.
    default: 1.
  conferenceData.isAutoMute
    integer    Whether to mute participants automatically when they join the meeting.
    * 0: Do not mute participants automatically.
    * 1: Mute participants automatically.
  conferenceData.isAutoRecord
    integer    Whether to enable recording automatically.
    * 0: Do not enable recording automatically.
    * 1: Enable recording automatically.
  conferenceData.chairJoinUri
    string    Link for the host to join the meeting.
  conferenceData.guestJoinUri
    string    Link for guests to join the meeting. The value can contain up to 1024 characters.
  conferenceData.audienceJoinUri
    string    Webinar URL for attendees to join. The value can contain up to 1024 characters.
  conferenceData.recordType
    integer    Recording type.
    * 0: no recording.
    * 1: live broadcast.
    * 2: recording.
    * 3: live broadcast and recording.
  conferenceData.auxAddress
    string    Live broadcast address of the presentation.
  conferenceData.liveAddress
    string    Live broadcast address of the video.
  conferenceData.recordAuxStream
    integer    Whether to record the presentation.
     * 0: Whether to record the presentation.
     * 1: Record the presentation.
  conferenceData.recordAuthType
    integer    Recording authentication mode. This parameter is valid only when recordType is set to 2 or 3.
     * 0: Users who obtain the link of the recording can watch or download the recording.
     * 1: Only enterprise users can watch or download the recording.
     * 2: Only meeting participants can view and download the recording.
  conferenceData.liveUrl
    string    Live broadcast address. (This parameter is returned when a live broadcast room is configured.)
  conferenceData.confConfigInfo.isSendNotify
    boolean    Whether to send emails. The default value is defined in the enterprise-level configuration.
    * true: Send emails.
    * false: Do not send emails.
  conferenceData.confConfigInfo.isSendSms
    boolean    Whether to send SMS notifications. The default value is defined in the enterprise-level configuration.
    * true: Send SMS notifications.
    * false: Do not send SMS notifications.
    > Only enterprises using commercial editions can send SMS notifications. For free enterprises, SMS notifications will not be sent even if isSendSms is set to true.
  conferenceData.confConfigInfo.isSendCalendar
    boolean    Whether to send calendar emails. The default value is defined in the enterprise-level configuration.
    * true: Send calendar emails.
    * false: Do not send calendar emails.
  conferenceData.confConfigInfo.isAutoMute
    boolean    Whether to mute the soft client of a guest when the guest joins the meeting. The default value is defined in the enterprise-level configuration.
    * true: Mute the guest automatically.
    * false: Do not mute the guest automatically.
  conferenceData.confConfigInfo.isHardTerminalAutoMute
    boolean    Whether to mute the hard terminal of a guest when the guest joins the meeting. The default value is defined in the enterprise-level configuration.
    * true: Mute the guest automatically.
    * false: Do not mute the guest automatically.
  conferenceData.confConfigInfo.isGuestFreePwd
    boolean    Whether guests can join the meeting without the guest password. This parameter is valid only for meetings with random IDs.
    * true: Guests can join the meeting without the guest password.
    * false: Guests can only join the meeting using the guest password.
  conferenceData.confConfigInfo.callInRestriction
    integer    Participants who can join the meeting.
    * 0: everyone.
    * 2: enterprise users.
    * 3: invited users.
  conferenceData.confConfigInfo.allowGuestStartConf
    boolean    Whether to allow guests to start the meeting. This parameter is valid only for meetings with random IDs.
    * true: Guests can start the meeting.
    * false: Guests cannot start the meeting
  conferenceData.confConfigInfo.guestPwd
    string    Guest password, which contains 4 to 16 digits.
  conferenceData.confConfigInfo.vmrIDType
    integer    Type of the ID of the cloud meeting room meeting.
    * 0: fixed ID.
    * 1: random ID.
  conferenceData.confConfigInfo.prolongLength
    integer    Duration for automatically extending a meeting. The recommended value range is 0–60.
    * 0: The meeting automatically ends when the end time arrives and is not extended.
    * Other values: The meeting is extended by the specified duration.
    > The meeting end time is calculated based on the meeting duration. For example, a two-hour meeting starts at 9:00 and ends at 11:00. If participants join the meeting at 8:00, the meeting automatically ends at 10:00.
  conferenceData.confConfigInfo.enableWaitingRoom
    boolean    Whether to enable the waiting room (valid only for RTC enterprises).
    * true: enable.
    * false: disable.
  conferenceData.confConfigInfo.isHostCameraOn
    boolean    Whether to enable the camera when the moderator joins the conference.
    * true：enable
    * false：disable
  conferenceData.confConfigInfo.isGuestCameraOn
    boolean    Whether to enable the camera when a guest joins a conference.
    * true：enable
    * false：disable
  conferenceData.vmrFlag
    integer    Whether to use a cloud meeting room to hold the scheduled meeting.
    * 0: Do not use any cloud meeting room.
    * 1: Use a cloud meeting room.
    The value of vmrConferenceID is used as the meeting ID displayed on the GUI. The conferenceID field is still used for meeting service operations such as querying meeting details, logging in to the meeting control system, and quickly joining a meeting.
  conferenceData.isHasRecordFile
    boolean    Whether a historical meeting has a recording file.
    * true: The historical meeting has a recording file.
    * false: The historical meeting does not have a recording file.
    Default value: false.
  conferenceData.vmrConferenceID
    string    Cloud meeting room ID. If vmrFlag is set to 1, this parameter cannot be empty.
  conferenceData.confUUID
    string    Cloud meeting room ID. If vmrFlag is set to 1, this parameter cannot be empty.
    > * The UUID is returned only when an instant meeting is created. It will not be returned for a scheduled meeting.
    > * You can obtain the UUID of a historical meeting by calling the API for [[Querying the Historical Meeting List](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0051.html)].
  conferenceData.partAttendeeInfo.[N].name
    string    Participant name or alias. The value can contain up to 96 characters.
  conferenceData.partAttendeeInfo.[N].phone
    string    Phone number. (Both the SIP and tel number formats are supported.) The value can contain up to 127 characters. phone, email, or sms must be specified.
    > If type is set to telepresence and the device used to join the meeting is a triple-screen telepresence, set this parameter to the middle screen number. (This field is reserved for triple-screen telepresence.)
  conferenceData.partAttendeeInfo.[N].phone2
    string    The value types are the same as those of the phone parameter. This field is reserved.
    > If type is set to telepresence and the device used to join the meeting is a triple-screen telepresence, set this parameter to the left screen number.
  conferenceData.partAttendeeInfo.[N].phone3
    string    The value types are the same as those of the phone parameter. This field is reserved.
    > If type is set to telepresence and the device used to join the meeting is a triple-screen telepresence, set this parameter to the right screen number.
  conferenceData.partAttendeeInfo.[N].type
    string    The default value is defined by the Huawei Cloud Meeting server. The enumerated values are as follows:
    * normal: soft client.
    * telepresence: telepresence. For uni-screen and triple-screen telepresence, use this value. This field is reserved.
    * terminal: meeting room or hard terminal.
    * outside: external participant.
    * mobile: mobile number.
    * telephone: telephone number. This field is reserved.
    * ideahub: ideahub.
  conferenceData.partAttendeeInfo.[N].role
    integer    Participant role in the meeting. Default value: 0.
    * 0: common participant.
    * 1: meeting host.
  conferenceData.partAttendeeInfo.[N].isMute
    integer    Whether to automatically mute a participant when the participant joins the meeting. This parameter is valid only when the participant is invited to an ongoing meeting.
    * 0: Do not mute participants automatically.
    * 1: Mute participants automatically.
    Default value: 0.
  conferenceData.terminlCount
    integer    Number of hard terminals, such as IdeaHubs and TE30.
  conferenceData.normalCount
    integer    Number of common terminals, such as PCs and mobile apps.
  conferenceData.deptName
    string    Name of the enterprise that the user who schedules the meeting belongs to. The value can contain up to 96 characters.
  conferenceData.vmrID
    string    Cloud meeting room ID.
  conferenceData.role
    string    Participant role.
    * chair: host.
    * general: participant or panelist.
    * audience: attendee.
    > * Return only when querying meeting details.
    > * Returns the role of the querier itself.
  conferenceData.webinar
    boolean    Whether the meeting is a webinar.
  conferenceData.onlineAttendeeAmount
    integer    Number of current online participants. Including participants who are invited to the conference and who actively join the conference.
    > This parameter is returned only in the "[[Query Online Conference List] (https://support.huaweicloud.com/api-meeting/meeting_21_0025.html)](tag:hws) [[Query Online Conference List] (https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0025.html)](tag:hk)" interface.
  conferenceData.multiStreamFlag
    integer    Whether the meeting is a multi-streaming video meeting.
    1: multi-streaming video meeting.
  conferenceData.confMode
    string    Meeting type.
    * COMMON: common meeting.
    * RTC: RTC meeting.
  conferenceData.scheduleVmr
    boolean    Whether the meeting is held in a cloud meeting room.
    * true: yes.
    * false: no.
  conferenceData.concurrentParticipants
    integer    Maximum number of participants in the meeting.
  conferenceData.supportSimultaneousInterpretation
    boolean    Whether to support simultaneous interpretation.
    * true: Support simultaneous interpretation.
    * false: Do not support simultaneous interpretation.
  conferenceData.picDisplay.manualSet
    integer    Whether continuous presence is customized.
    * 0: no.
    * 1: yes.
  conferenceData.picDisplay.imageType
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
  conferenceData.picDisplay.subscriberInPics.[N].index
    integer    Number of each screen in continuous presence. The number starts from 1.
  conferenceData.picDisplay.subscriberInPics.[N].id.[N]
    array<string>    Session ID of each screen (callNumber).
  conferenceData.picDisplay.subscriberInPics.[N].share
    integer    Whether the presentation is used. Options:
    * 0: no.
    * 1: yes.
  conferenceData.picDisplay.switchTime
    integer    Interval for displaying participants in turn, in seconds. This parameter is valid only when a screen contains multiple video sources.
  conferenceData.picDisplay.picLayoutInfo.x
    integer    Number of horizontal screens.
  conferenceData.picDisplay.picLayoutInfo.y
    integer    Number of vertical screens.
  conferenceData.picDisplay.picLayoutInfo.subPicLayoutInfoList.[N].id
    integer    Screen index.
  conferenceData.picDisplay.picLayoutInfo.subPicLayoutInfoList.[N].left
    integer    Screen index from left to right.
  conferenceData.picDisplay.picLayoutInfo.subPicLayoutInfoList.[N].top
    integer    Screen index from top to bottom.
  conferenceData.picDisplay.picLayoutInfo.subPicLayoutInfoList.[N].xSize
    integer    Horizontal size of the screen.
  conferenceData.picDisplay.picLayoutInfo.subPicLayoutInfoList.[N].ySize
    integer    Vertical size of the screen.
  conferenceData.subConfs.[N].cycleSubConfID
    string    UUID of a recurring meeting.
  conferenceData.subConfs.[N].conferenceID
    string    Meeting ID, which contains up to 32 characters.
  conferenceData.subConfs.[N].mediaType
    string    Media type of the meeting. The value consists of one or multiple enumerated values, which are separated by commas (,). The enumerated values are as follows:
    * Voice: voice.
    * Video: SD video.
    * HDVideo: HD video (This enumerated value and Video are mutually exclusive. If both values are specified, the system uses Video.)
    * Telepresence: telepresence. (This enumerated value is mutually exclusive with HDVideo and Video. If all the three values are specified, the system uses Telepresence.) This value is reserved.
    * Data: multimedia.
  conferenceData.subConfs.[N].startTime
    string    Meeting start time (format: YYYY-MM-DD HH:MM).
  conferenceData.subConfs.[N].endTime
    string    Meeting end time (format: YYYY-MM-DD HH:MM).
  conferenceData.subConfs.[N].isAutoRecord
    integer    Whether recording is enabled automatically.
  conferenceData.subConfs.[N].confConfigInfo.callInRestriction
    integer    Participants who can join the meeting.
    * 0: everyone.
    * 2: enterprise users.
    * 3: invited users.
  conferenceData.subConfs.[N].confConfigInfo.audienceCallInRestriction
    integer    Participants who can join the webinar.
    * 0: everyone.
    * 2: enterprise users and invited users.
  conferenceData.subConfs.[N].confConfigInfo.allowGuestStartConf
    boolean    Whether to allow guests to start the meeting. (This parameter is valid only for meetings with random IDs.)
    * true: Guests can start the meeting.
    * false: Guests cannot start the meeting.
  conferenceData.subConfs.[N].confConfigInfo.enableWaitingRoom
    boolean    Whether the waiting room is enabled.
  conferenceData.subConfs.[N].confConfigInfo.showAudienceCountInfo.showAudienceMode
    integer    Rule of displaying the number of attendees. The server calculates and delivers the number of attendees to clients.
    * 0: Do not display the number of participants.
    * 1: Multiply the number (N) of online or online and offline attendees. You can configure a multiplier X and attendee quantity base Y. Displayed number of attendees = N x X + Y. X can be accurate to one decimal place. If the value of N x X is not an integer, round it down. X ranges from 1 to 10, and Y ranges from 0 to 10,000.
  conferenceData.subConfs.[N].confConfigInfo.showAudienceCountInfo.baseAudienceCount
    integer    Attendee quantity base, ranging from 0 to 10,000.
  conferenceData.subConfs.[N].confConfigInfo.showAudienceCountInfo.multiple
    number    Multiplier, ranging from 1 to 10. The value can be accurate to one decimal place.
  conferenceData.subConfs.[N].recordAuthType
    integer    Recording authentication mode. This parameter is valid only when recordType is set to 2 or 3.
    * 0: Users who obtain the link of the recording can watch or download the recording.
    * 1: Only enterprise users can watch or download the recording.
    * 2: Only meeting participants can view and download the recording.
  conferenceData.subConfs.[N].description
    string    Meeting description, which contains up to 200 characters.
  conferenceData.cycleSubConfID
    string    UUID of the first recurring meeting.
  data.data.[N].participantID
    string    Participant ID.
  data.data.[N].name
    string    Participant name or alias.
  data.data.[N].subscriberID
    string    Number of the participant. This field is reserved.
  data.data.[N].role
    integer    Participant role in the meeting.
    * 1: meeting host.
    * 0: common participant.
  data.data.[N].state
    string    User status. Currently, the value is fixed to MEETTING.
  data.data.[N].address
    string    Information about the meeting room where a terminal is located. This field is reserved.
  data.data.[N].attendeeType
    string    The default value is defined by the Huawei Cloud Meeting server.
    * normal: soft client.
    * telepresence: telepresence. For uni-screen and triple-screen telepresence, use this value. This field is reserved.
    * terminal: meeting room or hard terminal.
    * outside: external participant.
    * mobile: mobile number.
    * telephone: telephone number. This field is reserved.
  data.data.[N].accountId
    string    Account ID of a participant.
    * In the account/password authentication scenario, use the ID of a Huawei Cloud Meeting account.
    * In the app ID authentication scenario, use the ID of a third-party user.
  data.data.[N].phone2
    string    If attendeeType is set to telepresence and the device used to join the meeting is a triple-screen telepresence, set this parameter to the left screen number. This field is reserved.
  data.data.[N].phone3
    string    If attendeeType is set to telepresence and the device used to join the meeting is a triple-screen telepresence, set this parameter to the left screen number. This field is reserved.
  data.data.[N].email
    string    Email address. The value can contain up to 255 characters.
  data.data.[N].sms
    string    Mobile number for receiving SMS notifications. The value can contain up to 127 characters.
  data.data.[N].deptName
    string    Department name. The value can contain up to 96 characters.
  data.data.[N].userUUID
    string    UUID of the user who schedules the meeting.
  data.data.[N].appId
    string    App ID. You can create an app ID for an app only once. For details, see [[Requesting an App ID](https://support.huaweicloud.com/intl/en-us/devg-meeting/meeting_20_0011.html#section1)].
  data.data.[N].isAutoInvite
    integer    Whether to automatically invite participants when the meeting starts. The default value is defined in the enterprise-level configuration. 0: Do not automatically invite participants.
    * 1: Automatically invite participants.
  data.data.[N].isNotOverlayPidName
    boolean    Whether site names are not superimposed.
    * true: Site names are not superimposed.
    * false: Site names are superimposed.
  data.offset
    integer    Offset of the number of records, that is, the number of records before this page.
  data.limit
    integer    Number of records on each page.
  data.count
    integer    Total number of records.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "conferenceData": {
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
  },
  "data": {
    "count": 2,
    "data": [
      {
        "attendeeType": "normal",
        "deptName": "Enterprise collaborative cloud service project group",
        "name": "Suzhou Branch",
        "participantID": "+991116006724",
        "userUUID": "ff80808167ef1edf0167f339533d05a6"
      },
      {
        "attendeeType": "normal",
        "deptName": "Enterprise collaborative cloud service project group",
        "name": "Hangzhou Branch",
        "participantID": "+991116008874",
        "userUUID": "ff80808167ef1edf0167f33fb195073b"
      }
    ],
    "limit": 20,
    "offset": 0
  }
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
