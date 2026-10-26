# ListOttChannelInfo

Queries channel information. Batch query is supported.

- Service: Live (Live)
- API Version: v1
- Request: `GET /v1/{{project_id}}/ott/channels`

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
    optional    string    query    Group name or application name.
  --domain
    optional    string    query    Ingest domain name.
  --id
    optional    string    query    Channel ID.
  --limit
    optional    integer    query    Number of records on each page. The value ranges from 1 to 100. The default value is **10**.
  --offset
    optional    integer    query    Offset, which is the position where the query starts. The value must be greater than or equal to 0.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Live ListOttChannelInfo/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Live ListOttChannelInfo/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "app_name": "value",
    "domain": "value",
    "id": "value",
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Live ListOttChannelInfo/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total number of channels.
  channels.[N].domain
    string    Ingest domain name of a channel.
  channels.[N].app_name
    string    Group name or application name.
  channels.[N].id
    string    Unique ID of a channel. This parameter is mandatory. You are not advised to enter underscores (_) in a channel ID. Otherwise, transcoding and snapshot capturing will be affected.
  channels.[N].name
    string    Channel name. This parameter is optional.
  channels.[N].state
    string    Channel status.
    - **ON**: After a channel is delivered, functions such as stream pull, transcoding, and recording are automatically enabled.
    - **OFF**: Only the channel information is saved but the channel is not started.
  channels.[N].mode
    string    Channel Mode.
    - **ADD_CDN**: One-stop service, with the origin server and CDN bound together (default).
    - **ONLY_OS**: Independent origin server service, with the CDN decoupled from the origin server.
  channels.[N].region
    string    This field is valid when mode is set to ONLY_OS, indicating the region where the channel is located.
  channels.[N].input.input_protocol
    string    Channel input stream protocol.
    - **FLV_PULL**
    - **RTMP_PUSH**
    - **RTMP_PULL**
    - **HLS_PULL**
    - **SRT_PULL**
    - **SRT_PUSH**
  channels.[N].input.sources.[N].url
    string    Channel source stream URL, which is used for external stream pull.
  channels.[N].input.sources.[N].bitrate
    integer    Bitrate. This parameter is mandatory when live transcoding is not required.
    
    Unit: bit/s. Value range: 0–104,857,600 (100 Mbit/s)
  channels.[N].input.sources.[N].width
    integer    Width corresponding to the resolution. This parameter is optional.
    
    Value range: 0–4096 (4K)
  channels.[N].input.sources.[N].height
    integer    Height corresponding to the resolution. This parameter is optional.
    
    Value range: 0–2160 (4K)
  channels.[N].input.sources.[N].enable_snapshot
    boolean    Whether to use the stream for snapshot capturing.
  channels.[N].input.sources.[N].bitrate_for3u8
    boolean    Whether to use **bitrate** to fix the bitrate. Default value: **false**
  channels.[N].input.sources.[N].passphrase
    string    Encryption information when the protocol is **SRT_PUSH**.
  channels.[N].input.sources.[N].pbkeylen
    integer    Srt encryption algorithm
  channels.[N].input.sources.[N].backup_urls.[N]
    array<string>    Standby streaming URL list
  channels.[N].input.sources.[N].stream_id
    string    Stream ID of the streaming URL when the protocol is **SRT_PULL**
  channels.[N].input.sources.[N].latency
    integer    Stream pull latency when the protocol is **SRT_PULL**
  channels.[N].input.secondary_sources.[N].url
    string    Channel source stream URL, which is used for external stream pull.
  channels.[N].input.secondary_sources.[N].bitrate
    integer    Bitrate. This parameter is mandatory when live transcoding is not required.
    
    Unit: bit/s. Value range: 0–104,857,600 (100 Mbit/s)
  channels.[N].input.secondary_sources.[N].width
    integer    Width corresponding to the resolution. This parameter is optional.
    
    Value range: 0–4096 (4K)
  channels.[N].input.secondary_sources.[N].height
    integer    Height corresponding to the resolution. This parameter is optional.
    
    Value range: 0–2160 (4K)
  channels.[N].input.secondary_sources.[N].bitrate_for3u8
    boolean    Whether to use **bitrate** to fix the bitrate. Default value: **false**
  channels.[N].input.secondary_sources.[N].passphrase
    string    Encryption information when the protocol is **SRT_PUSH**
  channels.[N].input.secondary_sources.[N].pbkeylen
    integer    Srt encryption algorithm
  channels.[N].input.secondary_sources.[N].backup_urls.[N]
    array<string>    Standby streaming URL list
  channels.[N].input.secondary_sources.[N].stream_id
    string    Stream ID of the streaming URL when the protocol is **SRT_PULL**
  channels.[N].input.secondary_sources.[N].latency
    integer    Stream pull latency when the protocol is **SRT_PULL**
  channels.[N].input.failover_conditions.input_loss_threshold_msec
    integer    Duration threshold for stopping input streams. When the threshold is reached, the primary/standby switchover is automatically triggered.
    
    Unit: millisecond. Value range: 0–3,600,000
  channels.[N].input.failover_conditions.input_preference
    string    Whether the primary ingest URL has the highest priority (**PRIMARY**) or the primary and standby URLs are switched equally (**EQUAL**).
    
    If equal switchover is used, you do not need to manually switch to the primary URL.
  channels.[N].input.max_bandwidth_limit
    integer    Maximum bandwidth when the stream pull protocol is **HLS_PULL**.
    If this parameter is not specified, the stream with the highest **BANDWIDTH** is selected by default.
  channels.[N].input.ip_port_mode
    boolean    When the stream push protocol is **SRT_PUSH** and streams are pushed to the origin server, the encoder does not support the input of **streamid**. In this case, set this parameter to **true**.
  channels.[N].input.ip_whitelist
    string    Customer push IP address trustlist when the type is SRT_PUSH
  channels.[N].input.scte35_source
    string    Advertised scte35 source.
    
    Only channels of the HLS_PULL type support this parameter. Currently, only SEGMENT is supported.
  channels.[N].input.ad_triggers.[N]
    array<string>    Ad Trigger Configuration.
    
    Values：
    - Splice insert
    - Provider advertisement
    - Distributor advertisement
    - Provider placement opportunity
    - Distributor placement opportunity
  channels.[N].input.audio_selectors.[N].name
    string    The name of the audio selector. Only uppercase letters, lowercase letters, digits, hyphens (-), and underscores (_) are supported.
    
    The name of each selector in the same channel must be unique.
  channels.[N].input.audio_selectors.[N].selector_settings.audio_language_selection.language_code
    string    Language Abbreviation, enter a language code of 2 or 3 lowercase letters.
  channels.[N].input.audio_selectors.[N].selector_settings.audio_language_selection.language_selection_policy
    string    Language Output Strategy。
    
    values:
    - LOOSE: Loose match. For example, eng preferentially matches the audio track whose language is English in the source stream. If no match is found, the audio track with the smallest PID is selected.
    - STRICT: For example, eng strictly matches the English audio track in the source stream. If no audio track is matched, the live media service automatically supplements a mute segment. When the audio selector is used to play a video, the video is muted.
  channels.[N].input.audio_selectors.[N].selector_settings.audio_pid_selection.pid
    integer    set pid value
  channels.[N].input.audio_selectors.[N].selector_settings.audio_hls_selection.name
    string    HLS audio selector name
  channels.[N].input.audio_selectors.[N].selector_settings.audio_hls_selection.group_id
    string    HLS audio selector GID
  channels.[N].encoder_settings.[N].template_id
    string    Transcoding template ID.
  channels.[N].record_settings.rollingbuffer_duration
    integer    Maximum replay recording duration. The recording is continuous in this period. This parameter is mandatory.
    
    Unit: second. The value **0** indicates that recording is not supported. The maximum recording duration is 14 days.
  channels.[N].endpoints.[N].hls_package.[N].id
    string    Unique package ID.
  channels.[N].endpoints.[N].hls_package.[N].url
    string    Streaming URL customized by the customer, including the method, domain name, path, and parameters.
  channels.[N].endpoints.[N].hls_package.[N].stream_selection.[N].key
    string    Parameter used for bitrate filtering in a streaming URL.
  channels.[N].endpoints.[N].hls_package.[N].stream_selection.[N].max_bandwidth
    integer    Maximum bitrate, in bit/s.
    Value range: 0-104,857,600 (100 Mbit/s)
  channels.[N].endpoints.[N].hls_package.[N].stream_selection.[N].min_bandwidth
    integer    Minimum bitrate, in bit/s.
    Value range: 0-104,857,600 (100 Mbit/s)
  channels.[N].endpoints.[N].hls_package.[N].hls_version
    string    HLS version number.
  channels.[N].endpoints.[N].hls_package.[N].segment_duration_seconds
    integer    Output segment duration of a channel. This parameter is mandatory.
    
    Unit: second. The value ranges from **1** to **10**.
  channels.[N].endpoints.[N].hls_package.[N].playlist_window_seconds
    integer    Total output segment duration of a channel. The value is the output segment duration multiplied by the number of segments. There are at least three returned segments.
    
    Unit: second. Value range: 0–86,400 (value of converting 24 hours to seconds)
  channels.[N].endpoints.[N].hls_package.[N].encryption.key_rotation_interval_seconds
    integer    Key cache time. If the key remains unchanged, the data is cached for seven days by default.
  channels.[N].endpoints.[N].hls_package.[N].encryption.encryption_method
    string    Encryption mode.
  channels.[N].endpoints.[N].hls_package.[N].encryption.level
    string    The options are as follows:
    - **content**: One channel corresponds to one key.
    - **profile**: One bitrate corresponds to one key.
    
    Default value: **content**
  channels.[N].endpoints.[N].hls_package.[N].encryption.resource_id
    string    DRM content ID generated by the customer.
  channels.[N].endpoints.[N].hls_package.[N].encryption.system_ids.[N]
    array<string>    Enumerated value of **system_id**.
  channels.[N].endpoints.[N].hls_package.[N].encryption.url
    string    DRM address for obtaining a key.
  channels.[N].endpoints.[N].hls_package.[N].encryption.speke_version
    string    drm speke version, only support 1.0
  channels.[N].endpoints.[N].hls_package.[N].encryption.request_mode
    string    request mode。
    
    value：
    * direct_http：HTTP(S) DRM。
    * functiongraph_proxy：Use FunctionGraph to visit DRM。
  channels.[N].endpoints.[N].hls_package.[N].encryption.http_headers.[N].key
    string    Key field name in the request header
  channels.[N].endpoints.[N].hls_package.[N].encryption.http_headers.[N].value
    string    Value corresponding to the key in the request header.
  channels.[N].endpoints.[N].hls_package.[N].encryption.urn
    string    The functiongraph_proxy request mode requires the functiongraph urn.
  channels.[N].endpoints.[N].hls_package.[N].ads
    object    Advertising configuration
  channels.[N].endpoints.[N].hls_package.[N].ext_args
    object    Other additional parameters
  channels.[N].endpoints.[N].hls_package.[N].request_args.record.[N].start_time
    string    Start time
  channels.[N].endpoints.[N].hls_package.[N].request_args.record.[N].end_time
    string    End time
  channels.[N].endpoints.[N].hls_package.[N].request_args.record.[N].format
    string    Format
  channels.[N].endpoints.[N].hls_package.[N].request_args.record.[N].unit
    string    Unit
  channels.[N].endpoints.[N].hls_package.[N].request_args.timeshift.[N].back_time
    string    Time shifting duration field name
  channels.[N].endpoints.[N].hls_package.[N].request_args.timeshift.[N].unit
    string    Unit
  channels.[N].endpoints.[N].hls_package.[N].request_args.live.[N].delay
    string    Delay field
  channels.[N].endpoints.[N].hls_package.[N].request_args.live.[N].unit
    string    Unit
  channels.[N].endpoints.[N].hls_package.[N].ad_marker.[N]
    array<string>    Ad marker。
    
    HLS Value：["ENHANCED_SCTE35"]。
  channels.[N].endpoints.[N].hls_package.[N].enable_access
    boolean    When **mode** is set to **ONLY_OS**, this parameter specifies whether the output can pull streams from the origin server. The default value is **false**.
    **true**: allowed
    **false**: not allowed
  channels.[N].endpoints.[N].hls_package.[N].allow_all_ip_access
    boolean    Whether to allow all IP addresses to access. The default value is **false**.
    **true**: allowed. The **ip_whitelist** configuration does not take effect.
    **false**: not allowed. The **ip_whitelist** configuration takes effect. Access is allowed only for IP addresses specified in **ip_whitelist**.
  channels.[N].endpoints.[N].hls_package.[N].ip_whitelist
    string    Whitelist of IP addresses that can pull streams from the origin server when **mode** is set to **ONLY_OS**.
  channels.[N].endpoints.[N].hls_package.[N].cdn_identifier_header.key
    string    Key field name in the request header
  channels.[N].endpoints.[N].hls_package.[N].cdn_identifier_header.value
    string    Value corresponding to the key in the request header.
  channels.[N].endpoints.[N].hls_package.[N].origin_domain_master
    string    Origin domain name – Primary region
    Same as **CreateOttChannelInfoReq.region**
    Regular expression: ^(\[a-zA-Z0-9]([a-zA-Z0-9\-]{0,61}[a-zA-Z0-9])?\.){2,}[a-zA-Z]{2,16}$
    Maximum length: 255 characters
  channels.[N].endpoints.[N].hls_package.[N].origin_domain_slave
    string    Origin domain name – Standby region
  channels.[N].endpoints.[N].hls_package.[N].manifest_name
    string    Name of the index file of the output.
    Default value: **index**
    Length: 0–128 characters
    Character set: letters, digits, hyphens (-), periods (.), and underscores (_). Paths with slashes (/) are not allowed.
  channels.[N].endpoints.[N].hls_package.[N].slave_url
    string    Custom streaming URL, including the method, domain name, and path.
  channels.[N].endpoints.[N].hls_package.[N].manifest_selection.stream_order
    string    Stream Sorting Mode
  channels.[N].endpoints.[N].hls_package.[N].manifest_selection.min_video_bandwidth
    integer    Minimum bit rate for video bit rate filtering
  channels.[N].endpoints.[N].hls_package.[N].manifest_selection.max_video_bandwidth
    integer    Maximum bit rate for video bit rate filtering
  channels.[N].endpoints.[N].dash_package.[N].id
    string    Unique package ID.
  channels.[N].endpoints.[N].dash_package.[N].url
    string    Streaming URL customized by the customer, including the method, domain name, path, and parameters.
  channels.[N].endpoints.[N].dash_package.[N].stream_selection.[N].key
    string    Parameter used for bitrate filtering in a streaming URL.
  channels.[N].endpoints.[N].dash_package.[N].stream_selection.[N].max_bandwidth
    integer    Maximum bitrate, in bit/s.
    Value range: 0-104,857,600 (100 Mbit/s)
  channels.[N].endpoints.[N].dash_package.[N].stream_selection.[N].min_bandwidth
    integer    Minimum bitrate, in bit/s.
    Value range: 0-104,857,600 (100 Mbit/s)
  channels.[N].endpoints.[N].dash_package.[N].segment_duration_seconds
    integer    Output segment duration of a channel. This parameter is mandatory.
    
    Unit: second. The value ranges from **1** to **10**.
  channels.[N].endpoints.[N].dash_package.[N].playlist_window_seconds
    integer    Total output segment duration of a channel. The value is the output segment duration multiplied by the number of segments. There are at least three returned segments.
    
    Unit: second. Value range: 0–86,400 (value of converting 24 hours to seconds)
  channels.[N].endpoints.[N].dash_package.[N].encryption.key_rotation_interval_seconds
    integer    Key cache time. If the key remains unchanged, the data is cached for seven days by default.
  channels.[N].endpoints.[N].dash_package.[N].encryption.encryption_method
    string    Encryption mode.
  channels.[N].endpoints.[N].dash_package.[N].encryption.level
    string    The options are as follows:
    - **content**: One channel corresponds to one key.
    - **profile**: One bitrate corresponds to one key.
    
    Default value: **content**
  channels.[N].endpoints.[N].dash_package.[N].encryption.resource_id
    string    DRM content ID generated by the customer.
  channels.[N].endpoints.[N].dash_package.[N].encryption.system_ids.[N]
    array<string>    Enumerated value of **system_id**.
  channels.[N].endpoints.[N].dash_package.[N].encryption.url
    string    DRM address for obtaining a key.
  channels.[N].endpoints.[N].dash_package.[N].encryption.speke_version
    string    drm speke version, only support 1.0
  channels.[N].endpoints.[N].dash_package.[N].encryption.request_mode
    string    request mode。
    
    value：
    * direct_http：HTTP(S) DRM。
    * functiongraph_proxy：Use FunctionGraph to visit DRM。
  channels.[N].endpoints.[N].dash_package.[N].encryption.http_headers.[N].key
    string    Key field name in the request header
  channels.[N].endpoints.[N].dash_package.[N].encryption.http_headers.[N].value
    string    Value corresponding to the key in the request header.
  channels.[N].endpoints.[N].dash_package.[N].encryption.urn
    string    The functiongraph_proxy request mode requires the functiongraph urn.
  channels.[N].endpoints.[N].dash_package.[N].ads
    object    Advertising configuration
  channels.[N].endpoints.[N].dash_package.[N].ext_args
    object    Other additional parameters
  channels.[N].endpoints.[N].dash_package.[N].request_args.record.[N].start_time
    string    Start time
  channels.[N].endpoints.[N].dash_package.[N].request_args.record.[N].end_time
    string    End time
  channels.[N].endpoints.[N].dash_package.[N].request_args.record.[N].format
    string    Format
  channels.[N].endpoints.[N].dash_package.[N].request_args.record.[N].unit
    string    Unit
  channels.[N].endpoints.[N].dash_package.[N].request_args.timeshift.[N].back_time
    string    Time shifting duration field name
  channels.[N].endpoints.[N].dash_package.[N].request_args.timeshift.[N].unit
    string    Unit
  channels.[N].endpoints.[N].dash_package.[N].request_args.live.[N].delay
    string    Delay field
  channels.[N].endpoints.[N].dash_package.[N].request_args.live.[N].unit
    string    Unit
  channels.[N].endpoints.[N].dash_package.[N].ad_marker
    string    ad_marker。
    
    DASH："xml+bin"。
  channels.[N].endpoints.[N].dash_package.[N].suggested_presentation_delay
    integer    Recommended stream delay
    Unit: second. Value range: 1 to 120
  channels.[N].endpoints.[N].dash_package.[N].minimum_update_period
    integer    Shortest index update period
    Unit: second. Value range: 1 to 120
  channels.[N].endpoints.[N].dash_package.[N].min_buffer_time
    integer    Minimum buffer time
    Unit: second. Value range: 1 to 120
  channels.[N].endpoints.[N].dash_package.[N].enable_access
    boolean    When **mode** is set to **ONLY_OS**, this parameter specifies whether the output can pull streams from the origin server. The default value is **false**.
    **true**: allowed
    **false**: not allowed
  channels.[N].endpoints.[N].dash_package.[N].allow_all_ip_access
    boolean    Whether to allow all IP addresses to access. The default value is **false**.
    **true**: allowed. The **ip_whitelist** configuration does not take effect.
    **false**: not allowed. The **ip_whitelist** configuration takes effect. Access is allowed only for IP addresses specified in **ip_whitelist**.
  channels.[N].endpoints.[N].dash_package.[N].ip_whitelist
    string    Whitelist of IP addresses that can pull streams from the origin server when **mode** is set to **ONLY_OS**.
  channels.[N].endpoints.[N].dash_package.[N].cdn_identifier_header.key
    string    Key field name in the request header
  channels.[N].endpoints.[N].dash_package.[N].cdn_identifier_header.value
    string    Value corresponding to the key in the request header.
  channels.[N].endpoints.[N].dash_package.[N].origin_domain_master
    string    Origin domain name – Primary region
    Same as **CreateOttChannelInfoReq.region**
    Regular expression: ^(\[a-zA-Z0-9]([a-zA-Z0-9\-]{0,61}[a-zA-Z0-9])?\.){2,}[a-zA-Z]{2,16}$
    Maximum length: 255 characters
  channels.[N].endpoints.[N].dash_package.[N].origin_domain_slave
    string    Origin domain name – Standby region
  channels.[N].endpoints.[N].dash_package.[N].manifest_name
    string    Name of the index file of the output.
    Default value: **index**
    Length: 0–128 characters
    Character set: letters, digits, hyphens (-), periods (.), and underscores (_). Paths with slashes (/) are not allowed.
  channels.[N].endpoints.[N].dash_package.[N].slave_url
    string    Custom streaming URL, including the method, domain name, and path.
  channels.[N].endpoints.[N].dash_package.[N].manifest_selection.stream_order
    string    Stream Sorting Mode
  channels.[N].endpoints.[N].dash_package.[N].manifest_selection.min_video_bandwidth
    integer    Minimum bit rate for video bit rate filtering
  channels.[N].endpoints.[N].dash_package.[N].manifest_selection.max_video_bandwidth
    integer    Maximum bit rate for video bit rate filtering
  channels.[N].endpoints.[N].mss_package.[N].id
    string    Unique package ID.
  channels.[N].endpoints.[N].mss_package.[N].url
    string    Streaming URL customized by the customer, including the method, domain name, path, and parameters.
  channels.[N].endpoints.[N].mss_package.[N].stream_selection.[N].key
    string    Parameter used for bitrate filtering in a streaming URL.
  channels.[N].endpoints.[N].mss_package.[N].stream_selection.[N].max_bandwidth
    integer    Maximum bitrate, in bit/s.
    Value range: 0-104,857,600 (100 Mbit/s)
  channels.[N].endpoints.[N].mss_package.[N].stream_selection.[N].min_bandwidth
    integer    Minimum bitrate, in bit/s.
    Value range: 0-104,857,600 (100 Mbit/s)
  channels.[N].endpoints.[N].mss_package.[N].segment_duration_seconds
    integer    Output segment duration of a channel. This parameter is mandatory.
    
    Unit: second. The value ranges from **1** to **10**.
  channels.[N].endpoints.[N].mss_package.[N].playlist_window_seconds
    integer    Total output segment duration of a channel. The value is the output segment duration multiplied by the number of segments. There are at least three returned segments.
    
    Unit: second. Value range: 0–86,400 (value of converting 24 hours to seconds)
  channels.[N].endpoints.[N].mss_package.[N].encryption.key_rotation_interval_seconds
    integer    Key cache time. If the key remains unchanged, the data is cached for seven days by default.
  channels.[N].endpoints.[N].mss_package.[N].encryption.encryption_method
    string    Encryption mode.
  channels.[N].endpoints.[N].mss_package.[N].encryption.level
    string    The options are as follows:
    - **content**: One channel corresponds to one key.
    - **profile**: One bitrate corresponds to one key.
    
    Default value: **content**
  channels.[N].endpoints.[N].mss_package.[N].encryption.resource_id
    string    DRM content ID generated by the customer.
  channels.[N].endpoints.[N].mss_package.[N].encryption.system_ids.[N]
    array<string>    Enumerated value of **system_id**.
  channels.[N].endpoints.[N].mss_package.[N].encryption.url
    string    DRM address for obtaining a key.
  channels.[N].endpoints.[N].mss_package.[N].encryption.speke_version
    string    drm speke version, only support 1.0
  channels.[N].endpoints.[N].mss_package.[N].encryption.request_mode
    string    request mode。
    
    value：
    * direct_http：HTTP(S) DRM。
    * functiongraph_proxy：Use FunctionGraph to visit DRM。
  channels.[N].endpoints.[N].mss_package.[N].encryption.http_headers.[N].key
    string    Key field name in the request header
  channels.[N].endpoints.[N].mss_package.[N].encryption.http_headers.[N].value
    string    Value corresponding to the key in the request header.
  channels.[N].endpoints.[N].mss_package.[N].encryption.urn
    string    The functiongraph_proxy request mode requires the functiongraph urn.
  channels.[N].endpoints.[N].mss_package.[N].ext_args
    object    Other additional parameters
  channels.[N].endpoints.[N].mss_package.[N].delay_segment
    integer    Playback delay, in seconds.
  channels.[N].endpoints.[N].mss_package.[N].request_args.record.[N].start_time
    string    Start time
  channels.[N].endpoints.[N].mss_package.[N].request_args.record.[N].end_time
    string    End time
  channels.[N].endpoints.[N].mss_package.[N].request_args.record.[N].format
    string    Format
  channels.[N].endpoints.[N].mss_package.[N].request_args.record.[N].unit
    string    Unit
  channels.[N].endpoints.[N].mss_package.[N].request_args.timeshift.[N].back_time
    string    Time shifting duration field name
  channels.[N].endpoints.[N].mss_package.[N].request_args.timeshift.[N].unit
    string    Unit
  channels.[N].endpoints.[N].mss_package.[N].request_args.live.[N].delay
    string    Delay field
  channels.[N].endpoints.[N].mss_package.[N].request_args.live.[N].unit
    string    Unit
  channels.[N].endpoints.[N].mss_package.[N].enable_access
    boolean    When **mode** is set to **ONLY_OS**, this parameter specifies whether the output can pull streams from the origin server. The default value is **false**.
    **true**: allowed
    **false**: not allowed
  channels.[N].endpoints.[N].mss_package.[N].allow_all_ip_access
    boolean    Whether to allow all IP addresses to access. The default value is **false**.
    **true**: allowed. The **ip_whitelist** configuration does not take effect.
    **false**: not allowed. The **ip_whitelist** configuration takes effect. Access is allowed only for IP addresses specified in **ip_whitelist**.
  channels.[N].endpoints.[N].mss_package.[N].ip_whitelist
    string    Whitelist of IP addresses that can pull streams from the origin server when **mode** is set to **ONLY_OS**.
  channels.[N].endpoints.[N].mss_package.[N].cdn_identifier_header.key
    string    Key field name in the request header
  channels.[N].endpoints.[N].mss_package.[N].cdn_identifier_header.value
    string    Value corresponding to the key in the request header.
  channels.[N].endpoints.[N].mss_package.[N].origin_domain_master
    string    Origin domain name – Primary region
    Same as **CreateOttChannelInfoReq.region**
    Regular expression: ^(\[a-zA-Z0-9]([a-zA-Z0-9\-]{0,61}[a-zA-Z0-9])?\.){2,}[a-zA-Z]{2,16}$
    Maximum length: 255 characters
  channels.[N].endpoints.[N].mss_package.[N].origin_domain_slave
    string    Origin domain name – Standby region
  channels.[N].endpoints.[N].mss_package.[N].manifest_name
    string    Name of the index file of the output.
    Default value: **index**
    Length: 0–128 characters
    Character set: letters, digits, hyphens (-), periods (.), and underscores (_). Paths with slashes (/) are not allowed.
  channels.[N].endpoints.[N].mss_package.[N].slave_url
    string    Custom streaming URL, including the method, domain name, and path.
  channels.[N].endpoints.[N].mss_package.[N].manifest_selection.stream_order
    string    Stream Sorting Mode
  channels.[N].endpoints.[N].mss_package.[N].manifest_selection.min_video_bandwidth
    integer    Minimum bit rate for video bit rate filtering
  channels.[N].endpoints.[N].mss_package.[N].manifest_selection.max_video_bandwidth
    integer    Maximum bit rate for video bit rate filtering
  channels.[N].encoder_settings_expand.audio_descriptions.[N].name
    string    Name of the audio output configuration. Only uppercase letters, lowercase letters, digits, hyphens (-), and underscores (_) are supported.
    
    Different audio output configuration names of the same channel must be unique.
  channels.[N].encoder_settings_expand.audio_descriptions.[N].audio_selector_name
    string    Audio Selector Name
  channels.[N].encoder_settings_expand.audio_descriptions.[N].language_code_control
    string    Language code control. The setting does not change the actual audio language, but changes only the audio language displayed externally.
    
    values:
    - FOLLOW_INPUT:If the output audio corresponding to the selected audio selector has a language, the language code and stream name are consistent with the language. Otherwise, the language code and stream name configured here are used. The default value is recommended.
    - USE_CONFIGURED：You can customize the language and stream name of the output audio based on the site requirements.
  channels.[N].encoder_settings_expand.audio_descriptions.[N].language_code
    string    Language code. Enter two or three lowercase letters.
  channels.[N].encoder_settings_expand.audio_descriptions.[N].stream_name
    string    Flow Name
  channels.[N].encoder_settings_expand.video_descriptions.gop_duration_seconds
    integer    User-defined GOP duration, in seconds. The value ranges from 0 to 10. The default value is 0, indicating that the source flow is followed. 7 and 9 are not supported. If the value is invalid, the default value is used.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "channels": [
    {
      "app_name": "ott",
      "domain": "push.testott.hls.com",
      "endpoints": [
        {
          "dash_package": [
            {
              "playlist_window_seconds": 3600,
              "request_args": {
                "live": null,
                "record": [
                  {
                    "end_time": "end",
                    "format": "timestamp",
                    "start_time": "begin",
                    "unit": "second"
                  }
                ],
                "timeshift": [
                  {
                    "back_time": "begin",
                    "unit": "second"
                  }
                ]
              },
              "segment_duration_seconds": 4,
              "stream_selection": [
                {
                  "key": "bitrate=900000-1800000",
                  "max_bandwidth": 1800000,
                  "min_bandwidth": 900000
                }
              ],
              "url": "pull.testott.hls.com/ott/test/index.mpd"
            }
          ],
          "hls_package": [
            {
              "hls_version": "1",
              "playlist_window_seconds": 3600,
              "request_args": {
                "live": null,
                "record": [
                  {
                    "end_time": "end",
                    "format": "timestamp",
                    "start_time": "begin",
                    "unit": "second"
                  }
                ],
                "timeshift": [
                  {
                    "back_time": "begin",
                    "unit": "second"
                  }
                ]
              },
              "segment_duration_seconds": 4,
              "stream_selection": [
                {
                  "key": "sss",
                  "max_bandwidth": 0,
                  "min_bandwidth": 0
                }
              ],
              "url": "pull.testott.hls.com/ott/test/index.m3u8"
            }
          ],
          "mss_package": [
            {
              "playlist_window_seconds": 3600,
              "request_args": {
                "live": null,
                "record": [
                  {
                    "end_time": "end",
                    "format": "timestamp",
                    "start_time": "begin",
                    "unit": "second"
                  }
                ],
                "timeshift": [
                  {
                    "back_time": "begin",
                    "unit": "second"
                  }
                ]
              },
              "segment_duration_seconds": 4,
              "stream_selection": [
                {
                  "key": "bitrate=900000-1800000",
                  "max_bandwidth": 1800000,
                  "min_bandwidth": 900000
                }
              ],
              "url": "pull.testott.hls.com/ott/channel/manifest"
            }
          ]
        }
      ],
      "id": "test",
      "input": {
        "failover_conditions": {
          "input_loss_threshold_msec": 100,
          "input_preference": "EQUAL"
        },
        "input_protocol": "RTMP_PUSH",
        "sources": [
          {
            "bitrate": 1024,
            "height": 100,
            "url": "rtmp://push.testott.hls.com/ott/test_1024?request_source=ott\u0026channel_id=test",
            "width": 100
          }
        ]
      },
      "name": "testname",
      "record_settings": {
        "rollingbuffer_duration": 86400
      },
      "state": "OFF"
    }
  ],
  "total": 1
}
```
### Error response example (HTTP 400)

```json
{
  "app_name": "ott",
  "domain": "push.testott.hls.com",
  "id": "agbc",
  "result_code": "LIVE.103011019",
  "result_msg": "The resource to access is not exists"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
