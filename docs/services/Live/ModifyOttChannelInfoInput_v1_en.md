# ModifyOttChannelInfoInput

Modifies channel input stream information.

- Service: Live (Live)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/ott/channels/input`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --Access-Control-Allow-External
    optional    string    header    Service authentication token. If authentication is enabled for a service, **Access-Control-Allow-External** must be carried to access the service.
  --Access-Control-Allow-Internal
    optional    string    header    Service authentication token. If authentication is enabled for a service, **Access-Control-Allow-Internal** must be carried to access the service.
  --app_name
    required    string    body    Group name or application name.
  --domain
    required    string    body    Ingest domain name of a channel.
  --id
    required    string    body    Unique ID of a channel. This parameter is mandatory.
  --encoder_settings_expand.audio_descriptions.[N].audio_selector_name
    optional    string    body    Audio Selector Name
  --encoder_settings_expand.audio_descriptions.[N].language_code
    optional    string    body    Language code. Enter two or three lowercase letters.
  --encoder_settings_expand.audio_descriptions.[N].language_code_control
    optional    string    body    Language code control. The setting does not change the actual audio language, but changes only the audio language displayed externally.
    
    values:
    - FOLLOW_INPUT:If the output audio corresponding to the selected audio selector has a language, the language code and stream name are consistent with the language. Otherwise, the language code and stream name configured here are used. The default value is recommended.
    - USE_CONFIGURED：You can customize the language and stream name of the output audio based on the site requirements.
  --encoder_settings_expand.audio_descriptions.[N].name
    optional    string    body    Name of the audio output configuration. Only uppercase letters, lowercase letters, digits, hyphens (-), and underscores (_) are supported.
    
    Different audio output configuration names of the same channel must be unique.
  --encoder_settings_expand.audio_descriptions.[N].stream_name
    optional    string    body    Flow Name
  --encoder_settings_expand.video_descriptions.gop_duration_seconds
    optional    integer    body    User-defined GOP duration, in seconds. The value ranges from 0 to 10. The default value is 0, indicating that the source flow is followed. 7 and 9 are not supported. If the value is invalid, the default value is used.
  --input.ad_triggers.[N]
    optional    array<string>    body    Ad Trigger Configuration.
    
    Values：
    - Splice insert
    - Provider advertisement
    - Distributor advertisement
    - Provider placement opportunity
    - Distributor placement opportunity
  --input.audio_selectors.[N].name
    optional    string    body    The name of the audio selector. Only uppercase letters, lowercase letters, digits, hyphens (-), and underscores (_) are supported.
    
    The name of each selector in the same channel must be unique.
  --input.audio_selectors.[N].selector_settings.audio_hls_selection.group_id
    optional    string    body    HLS audio selector GID
  --input.audio_selectors.[N].selector_settings.audio_hls_selection.name
    optional    string    body    HLS audio selector name
  --input.audio_selectors.[N].selector_settings.audio_language_selection.language_code
    optional    string    body    Language Abbreviation, enter a language code of 2 or 3 lowercase letters.
  --input.audio_selectors.[N].selector_settings.audio_language_selection.language_selection_policy
    optional    string    body    Language Output Strategy。
    
    values:
    - LOOSE: Loose match. For example, eng preferentially matches the audio track whose language is English in the source stream. If no match is found, the audio track with the smallest PID is selected.
    - STRICT: For example, eng strictly matches the English audio track in the source stream. If no audio track is matched, the live media service automatically supplements a mute segment. When the audio selector is used to play a video, the video is muted.
  --input.audio_selectors.[N].selector_settings.audio_pid_selection.pid
    optional    integer    body    set pid value
  --input.failover_conditions.input_loss_threshold_msec
    optional    integer    body    Duration threshold for stopping input streams. When the threshold is reached, the primary/standby switchover is automatically triggered.
    
    Unit: millisecond. Value range: 0–3,600,000
  --input.failover_conditions.input_preference
    optional    string    body    Whether the primary ingest URL has the highest priority (**PRIMARY**) or the primary and standby URLs are switched equally (**EQUAL**).
    
    If equal switchover is used, you do not need to manually switch to the primary URL.
  --input.input_protocol
    optional    string    body    Channel input stream protocol.
    - **FLV_PULL**
    - **RTMP_PUSH**
    - **RTMP_PULL**
    - **HLS_PULL**
    - **SRT_PULL**
    - **SRT_PUSH**
  --input.ip_port_mode
    optional    boolean    body    When the stream push protocol is **SRT_PUSH** and streams are pushed to the origin server, the encoder does not support the input of **streamid**. In this case, set this parameter to **true**.
  --input.ip_whitelist
    optional    string    body    Customer push IP address trustlist when the type is SRT_PUSH
  --input.max_bandwidth_limit
    optional    integer    body    Maximum bandwidth when the stream pull protocol is **HLS_PULL**.
    If this parameter is not specified, the stream with the highest **BANDWIDTH** is selected by default.
  --input.scte35_source
    optional    string    body    Advertised scte35 source.
    
    Only channels of the HLS_PULL type support this parameter. Currently, only SEGMENT is supported.
  --input.secondary_sources.[N].backup_urls.[N]
    optional    array<string>    body    Standby streaming URL list
  --input.secondary_sources.[N].bitrate
    optional    integer    body    Bitrate. This parameter is mandatory when live transcoding is not required.
    
    Unit: bit/s. Value range: 0–104,857,600 (100 Mbit/s)
  --input.secondary_sources.[N].bitrate_for3u8
    optional    boolean    body    Whether to use **bitrate** to fix the bitrate. Default value: **false**
  --input.secondary_sources.[N].height
    optional    integer    body    Height corresponding to the resolution. This parameter is optional.
    
    Value range: 0–2160 (4K)
  --input.secondary_sources.[N].latency
    optional    integer    body    Stream pull latency when the protocol is **SRT_PULL**
  --input.secondary_sources.[N].passphrase
    optional    string    body    Encryption information when the protocol is **SRT_PUSH**
  --input.secondary_sources.[N].pbkeylen
    optional    integer    body    Srt encryption algorithm
  --input.secondary_sources.[N].stream_id
    optional    string    body    Stream ID of the streaming URL when the protocol is **SRT_PULL**
  --input.secondary_sources.[N].url
    optional    string    body    Channel source stream URL, which is used for external stream pull.
  --input.secondary_sources.[N].width
    optional    integer    body    Width corresponding to the resolution. This parameter is optional.
    
    Value range: 0–4096 (4K)
  --input.sources.[N].backup_urls.[N]
    optional    array<string>    body    Standby streaming URL list
  --input.sources.[N].bitrate
    optional    integer    body    Bitrate. This parameter is mandatory when live transcoding is not required.
    
    Unit: bit/s. Value range: 0–104,857,600 (100 Mbit/s)
  --input.sources.[N].bitrate_for3u8
    optional    boolean    body    Whether to use **bitrate** to fix the bitrate. Default value: **false**
  --input.sources.[N].enable_snapshot
    optional    boolean    body    Whether to use the stream for snapshot capturing.
  --input.sources.[N].height
    optional    integer    body    Height corresponding to the resolution. This parameter is optional.
    
    Value range: 0–2160 (4K)
  --input.sources.[N].latency
    optional    integer    body    Stream pull latency when the protocol is **SRT_PULL**
  --input.sources.[N].passphrase
    optional    string    body    Encryption information when the protocol is **SRT_PUSH**.
  --input.sources.[N].pbkeylen
    optional    integer    body    Srt encryption algorithm
  --input.sources.[N].stream_id
    optional    string    body    Stream ID of the streaming URL when the protocol is **SRT_PULL**
  --input.sources.[N].url
    optional    string    body    Channel source stream URL, which is used for external stream pull.
  --input.sources.[N].width
    optional    integer    body    Width corresponding to the resolution. This parameter is optional.
    
    Value range: 0–4096 (4K)
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Live ModifyOttChannelInfoInput/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Live ModifyOttChannelInfoInput/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "app_name": "live",
    "domain": "www.huaweiott.pushdomain.com",
    "encoder_settings_expand": {
      "audio_descriptions": [
        {
          "audio_selector_name": "test",
          "language_code": "cn",
          "language_code_control": "FOLLOW_INPUT",
          "name": "test",
          "stream_name": "Arabic"
        }
      ],
      "video_descriptions": {
        "gop_duration_seconds": 0
      }
    },
    "id": "channelId",
    "input": {
      "ad_triggers": [
        {}
      ],
      "audio_selectors": [
        {
          "name": "string",
          "selector_settings": {
            "audio_hls_selection": {
              "group_id": "string",
              "name": "string"
            },
            "audio_language_selection": {
              "language_code": "string",
              "language_selection_policy": "LOOSE"
            },
            "audio_pid_selection": {
              "pid": 0
            }
          }
        }
      ],
      "failover_conditions": {
        "input_loss_threshold_msec": 0,
        "input_preference": "EQUAL"
      },
      "input_protocol": "FLV_PULL",
      "ip_port_mode": true,
      "ip_whitelist": "string",
      "max_bandwidth_limit": 0,
      "scte35_source": "SEGMENTS,MANIFEST",
      "secondary_sources": [
        {
          "backup_urls": [
            {}
          ],
          "bitrate": 0,
          "bitrate_for3u8": true,
          "height": 0,
          "latency": 0,
          "passphrase": "string",
          "pbkeylen": 0,
          "stream_id": "string",
          "url": "string",
          "width": 0
        }
      ],
      "sources": [
        {
          "backup_urls": [
            {}
          ],
          "bitrate": 0,
          "bitrate_for3u8": true,
          "enable_snapshot": true,
          "height": 0,
          "latency": 0,
          "passphrase": "string",
          "pbkeylen": 0,
          "stream_id": "string",
          "url": "string",
          "width": 0
        }
      ]
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Live ModifyOttChannelInfoInput/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  result_code
    string    Error code.
  result_msg
    string    Error description.
  domain
    string    Ingest domain name.
  app_name
    string    Group name or application name. This parameter is mandatory.
  id
    string    Unique ID of a channel. This parameter is mandatory.
  sources.[N].url
    string    RTMP ingest URL.
  sources.[N].bitrate
    integer    Bitrate.
    
    Unit: bit/s. Value range: 0–104,857,600 (100 Mbit/s)
  sources.[N].width
    integer    Width corresponding to the resolution. Value range: 0–4096 (4K)
  sources.[N].height
    integer    Height corresponding to the resolution. Value range: 0–2160 (4K)
  sources.[N].enable_snapshot
    boolean    Whether to use the stream for snapshot capturing.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "app_name": "ott",
  "domain": "push.testott.hls.com",
  "id": "test",
  "result_code": "LIVE.100000000",
  "result_msg": "SUCCESS"
}
```
### Error response example (HTTP 400)

```json
{
  "app_name": "test",
  "domain": "push.testott.hls.com",
  "id": "test-abc",
  "result_code": "LIVE.103011019",
  "result_msg": "The resource to access is not exists"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
