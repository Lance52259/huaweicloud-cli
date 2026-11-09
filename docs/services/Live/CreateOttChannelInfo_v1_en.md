# CreateOttChannelInfo

Creates an OTT channel.

- Service: Live (Live)
- API Version: v1
- Request: `POST /v1/{{project_id}}/ott/channels`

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
    required    string    body    Unique ID of a channel. This parameter is mandatory. You are not advised to enter underscores (_) in a channel ID. Otherwise, transcoding and snapshot capturing will be affected.
  --input.input_protocol
    required    string    body    Channel input stream protocol.
    - **FLV_PULL**
    - **RTMP_PUSH**
    - **RTMP_PULL**
    - **HLS_PULL**
    - **SRT_PULL**
    - **SRT_PUSH**
  --record_settings.rollingbuffer_duration
    required    integer    body    Maximum replay recording duration. The recording is continuous in this period. This parameter is mandatory.
    
    Unit: second. The value **0** indicates that recording is not supported. The maximum recording duration is 14 days.
  --state
    required    string    body    Channel status.
    - **ON**: After a channel is delivered, functions such as stream pull, transcoding, and recording are automatically enabled.
    - **OFF**: Only the channel information is saved but the channel is not started.
  --encoder_settings.[N].template_id
    optional    string    body    Transcoding template ID.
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
  --endpoints.[N].dash_package.[N].ad_marker
    optional    string    body    ad_marker。
    
    DASH："xml+bin"。
  --endpoints.[N].dash_package.[N].ads
    optional    object    body    Advertising configuration
  --endpoints.[N].dash_package.[N].allow_all_ip_access
    optional    boolean    body    Whether to allow all IP addresses to access. The default value is **false**.
    **true**: allowed. The **ip_whitelist** configuration does not take effect.
    **false**: not allowed. The **ip_whitelist** configuration takes effect. Access is allowed only for IP addresses specified in **ip_whitelist**.
  --endpoints.[N].dash_package.[N].cdn_identifier_header.key
    optional    string    body    Key field name in the request header
  --endpoints.[N].dash_package.[N].cdn_identifier_header.value
    optional    string    body    Value corresponding to the key in the request header.
  --endpoints.[N].dash_package.[N].enable_access
    optional    boolean    body    When **mode** is set to **ONLY_OS**, this parameter specifies whether the output can pull streams from the origin server. The default value is **false**.
    **true**: allowed
    **false**: not allowed
  --endpoints.[N].dash_package.[N].encryption.encryption_method
    optional    string    body    Encryption mode.
  --endpoints.[N].dash_package.[N].encryption.http_headers.[N].key
    optional    string    body    Key field name in the request header
  --endpoints.[N].dash_package.[N].encryption.http_headers.[N].value
    optional    string    body    Value corresponding to the key in the request header.
  --endpoints.[N].dash_package.[N].encryption.key_rotation_interval_seconds
    optional    integer    body    Key cache time. If the key remains unchanged, the data is cached for seven days by default.
  --endpoints.[N].dash_package.[N].encryption.level
    optional    string    body    The options are as follows:
    - **content**: One channel corresponds to one key.
    - **profile**: One bitrate corresponds to one key.
    
    Default value: **content**
  --endpoints.[N].dash_package.[N].encryption.request_mode
    optional    string    body    request mode。
    
    value：
    * direct_http：HTTP(S) DRM。
    * functiongraph_proxy：Use FunctionGraph to visit DRM。
  --endpoints.[N].dash_package.[N].encryption.resource_id
    optional    string    body    DRM content ID generated by the customer.
  --endpoints.[N].dash_package.[N].encryption.speke_version
    optional    string    body    drm speke version, only support 1.0
  --endpoints.[N].dash_package.[N].encryption.system_ids.[N]
    optional    array<string>    body    Enumerated value of **system_id**.
  --endpoints.[N].dash_package.[N].encryption.url
    optional    string    body    DRM address for obtaining a key.
  --endpoints.[N].dash_package.[N].encryption.urn
    optional    string    body    The functiongraph_proxy request mode requires the functiongraph urn.
  --endpoints.[N].dash_package.[N].ext_args
    optional    object    body    Other additional parameters
  --endpoints.[N].dash_package.[N].id
    optional    string    body    Unique package ID.
  --endpoints.[N].dash_package.[N].ip_whitelist
    optional    string    body    Whitelist of IP addresses that can pull streams from the origin server when **mode** is set to **ONLY_OS**.
  --endpoints.[N].dash_package.[N].manifest_name
    optional    string    body    Name of the index file of the output.
    Default value: **index**
    Length: 0–128 characters
    Character set: letters, digits, hyphens (-), periods (.), and underscores (_). Paths with slashes (/) are not allowed.
  --endpoints.[N].dash_package.[N].manifest_selection.max_video_bandwidth
    optional    integer    body    Maximum bit rate for video bit rate filtering
  --endpoints.[N].dash_package.[N].manifest_selection.min_video_bandwidth
    optional    integer    body    Minimum bit rate for video bit rate filtering
  --endpoints.[N].dash_package.[N].manifest_selection.stream_order
    optional    string    body    Stream Sorting Mode
  --endpoints.[N].dash_package.[N].min_buffer_time
    optional    integer    body    Minimum buffer time
    Unit: second. Value range: 1 to 120
  --endpoints.[N].dash_package.[N].minimum_update_period
    optional    integer    body    Shortest index update period
    Unit: second. Value range: 1 to 120
  --endpoints.[N].dash_package.[N].origin_domain_master
    optional    string    body    Origin domain name – Primary region
    Same as **CreateOttChannelInfoReq.region**
    Regular expression: ^(\[a-zA-Z0-9]([a-zA-Z0-9\-]{0,61}[a-zA-Z0-9])?\.){2,}[a-zA-Z]{2,16}$
    Maximum length: 255 characters
  --endpoints.[N].dash_package.[N].origin_domain_slave
    optional    string    body    Origin domain name – Standby region
  --endpoints.[N].dash_package.[N].playlist_window_seconds
    optional    integer    body    Total output segment duration of a channel. The value is the output segment duration multiplied by the number of segments. There are at least three returned segments.
    
    Unit: second. Value range: 0–86,400 (value of converting 24 hours to seconds)
  --endpoints.[N].dash_package.[N].request_args.live.[N].delay
    optional    string    body    Delay field
  --endpoints.[N].dash_package.[N].request_args.live.[N].unit
    optional    string    body    Unit
  --endpoints.[N].dash_package.[N].request_args.record.[N].end_time
    optional    string    body    End time
  --endpoints.[N].dash_package.[N].request_args.record.[N].format
    optional    string    body    Format
  --endpoints.[N].dash_package.[N].request_args.record.[N].start_time
    optional    string    body    Start time
  --endpoints.[N].dash_package.[N].request_args.record.[N].unit
    optional    string    body    Unit
  --endpoints.[N].dash_package.[N].request_args.timeshift.[N].back_time
    optional    string    body    Time shifting duration field name
  --endpoints.[N].dash_package.[N].request_args.timeshift.[N].unit
    optional    string    body    Unit
  --endpoints.[N].dash_package.[N].segment_duration_seconds
    optional    integer    body    Output segment duration of a channel. This parameter is mandatory.
    
    Unit: second. The value ranges from **1** to **10**.
  --endpoints.[N].dash_package.[N].slave_url
    optional    string    body    Custom streaming URL, including the method, domain name, and path.
  --endpoints.[N].dash_package.[N].stream_selection.[N].key
    optional    string    body    Parameter used for bitrate filtering in a streaming URL.
  --endpoints.[N].dash_package.[N].stream_selection.[N].max_bandwidth
    optional    integer    body    Maximum bitrate, in bit/s.
    Value range: 0-104,857,600 (100 Mbit/s)
  --endpoints.[N].dash_package.[N].stream_selection.[N].min_bandwidth
    optional    integer    body    Minimum bitrate, in bit/s.
    Value range: 0-104,857,600 (100 Mbit/s)
  --endpoints.[N].dash_package.[N].suggested_presentation_delay
    optional    integer    body    Recommended stream delay
    Unit: second. Value range: 1 to 120
  --endpoints.[N].dash_package.[N].url
    optional    string    body    Streaming URL customized by the customer, including the method, domain name, path, and parameters.
  --endpoints.[N].hls_package.[N].ad_marker.[N]
    optional    array<string>    body    Ad marker。
    
    HLS Value：["ENHANCED_SCTE35"]。
  --endpoints.[N].hls_package.[N].ads
    optional    object    body    Advertising configuration
  --endpoints.[N].hls_package.[N].allow_all_ip_access
    optional    boolean    body    Whether to allow all IP addresses to access. The default value is **false**.
    **true**: allowed. The **ip_whitelist** configuration does not take effect.
    **false**: not allowed. The **ip_whitelist** configuration takes effect. Access is allowed only for IP addresses specified in **ip_whitelist**.
  --endpoints.[N].hls_package.[N].cdn_identifier_header.key
    optional    string    body    Key field name in the request header
  --endpoints.[N].hls_package.[N].cdn_identifier_header.value
    optional    string    body    Value corresponding to the key in the request header.
  --endpoints.[N].hls_package.[N].enable_access
    optional    boolean    body    When **mode** is set to **ONLY_OS**, this parameter specifies whether the output can pull streams from the origin server. The default value is **false**.
    **true**: allowed
    **false**: not allowed
  --endpoints.[N].hls_package.[N].encryption.encryption_method
    optional    string    body    Encryption mode.
  --endpoints.[N].hls_package.[N].encryption.http_headers.[N].key
    optional    string    body    Key field name in the request header
  --endpoints.[N].hls_package.[N].encryption.http_headers.[N].value
    optional    string    body    Value corresponding to the key in the request header.
  --endpoints.[N].hls_package.[N].encryption.key_rotation_interval_seconds
    optional    integer    body    Key cache time. If the key remains unchanged, the data is cached for seven days by default.
  --endpoints.[N].hls_package.[N].encryption.level
    optional    string    body    The options are as follows:
    - **content**: One channel corresponds to one key.
    - **profile**: One bitrate corresponds to one key.
    
    Default value: **content**
  --endpoints.[N].hls_package.[N].encryption.request_mode
    optional    string    body    request mode。
    
    value：
    * direct_http：HTTP(S) DRM。
    * functiongraph_proxy：Use FunctionGraph to visit DRM。
  --endpoints.[N].hls_package.[N].encryption.resource_id
    optional    string    body    DRM content ID generated by the customer.
  --endpoints.[N].hls_package.[N].encryption.speke_version
    optional    string    body    drm speke version, only support 1.0
  --endpoints.[N].hls_package.[N].encryption.system_ids.[N]
    optional    array<string>    body    Enumerated value of **system_id**.
  --endpoints.[N].hls_package.[N].encryption.url
    optional    string    body    DRM address for obtaining a key.
  --endpoints.[N].hls_package.[N].encryption.urn
    optional    string    body    The functiongraph_proxy request mode requires the functiongraph urn.
  --endpoints.[N].hls_package.[N].ext_args
    optional    object    body    Other additional parameters
  --endpoints.[N].hls_package.[N].hls_version
    optional    string    body    HLS version number.
  --endpoints.[N].hls_package.[N].id
    optional    string    body    Unique package ID.
  --endpoints.[N].hls_package.[N].ip_whitelist
    optional    string    body    Whitelist of IP addresses that can pull streams from the origin server when **mode** is set to **ONLY_OS**.
  --endpoints.[N].hls_package.[N].manifest_name
    optional    string    body    Name of the index file of the output.
    Default value: **index**
    Length: 0–128 characters
    Character set: letters, digits, hyphens (-), periods (.), and underscores (_). Paths with slashes (/) are not allowed.
  --endpoints.[N].hls_package.[N].manifest_selection.max_video_bandwidth
    optional    integer    body    Maximum bit rate for video bit rate filtering
  --endpoints.[N].hls_package.[N].manifest_selection.min_video_bandwidth
    optional    integer    body    Minimum bit rate for video bit rate filtering
  --endpoints.[N].hls_package.[N].manifest_selection.stream_order
    optional    string    body    Stream Sorting Mode
  --endpoints.[N].hls_package.[N].origin_domain_master
    optional    string    body    Origin domain name – Primary region
    Same as **CreateOttChannelInfoReq.region**
    Regular expression: ^(\[a-zA-Z0-9]([a-zA-Z0-9\-]{0,61}[a-zA-Z0-9])?\.){2,}[a-zA-Z]{2,16}$
    Maximum length: 255 characters
  --endpoints.[N].hls_package.[N].origin_domain_slave
    optional    string    body    Origin domain name – Standby region
  --endpoints.[N].hls_package.[N].playlist_window_seconds
    optional    integer    body    Total output segment duration of a channel. The value is the output segment duration multiplied by the number of segments. There are at least three returned segments.
    
    Unit: second. Value range: 0–86,400 (value of converting 24 hours to seconds)
  --endpoints.[N].hls_package.[N].request_args.live.[N].delay
    optional    string    body    Delay field
  --endpoints.[N].hls_package.[N].request_args.live.[N].unit
    optional    string    body    Unit
  --endpoints.[N].hls_package.[N].request_args.record.[N].end_time
    optional    string    body    End time
  --endpoints.[N].hls_package.[N].request_args.record.[N].format
    optional    string    body    Format
  --endpoints.[N].hls_package.[N].request_args.record.[N].start_time
    optional    string    body    Start time
  --endpoints.[N].hls_package.[N].request_args.record.[N].unit
    optional    string    body    Unit
  --endpoints.[N].hls_package.[N].request_args.timeshift.[N].back_time
    optional    string    body    Time shifting duration field name
  --endpoints.[N].hls_package.[N].request_args.timeshift.[N].unit
    optional    string    body    Unit
  --endpoints.[N].hls_package.[N].segment_duration_seconds
    optional    integer    body    Output segment duration of a channel. This parameter is mandatory.
    
    Unit: second. The value ranges from **1** to **10**.
  --endpoints.[N].hls_package.[N].slave_url
    optional    string    body    Custom streaming URL, including the method, domain name, and path.
  --endpoints.[N].hls_package.[N].stream_selection.[N].key
    optional    string    body    Parameter used for bitrate filtering in a streaming URL.
  --endpoints.[N].hls_package.[N].stream_selection.[N].max_bandwidth
    optional    integer    body    Maximum bitrate, in bit/s.
    Value range: 0-104,857,600 (100 Mbit/s)
  --endpoints.[N].hls_package.[N].stream_selection.[N].min_bandwidth
    optional    integer    body    Minimum bitrate, in bit/s.
    Value range: 0-104,857,600 (100 Mbit/s)
  --endpoints.[N].hls_package.[N].url
    optional    string    body    Streaming URL customized by the customer, including the method, domain name, path, and parameters.
  --endpoints.[N].mss_package.[N].allow_all_ip_access
    optional    boolean    body    Whether to allow all IP addresses to access. The default value is **false**.
    **true**: allowed. The **ip_whitelist** configuration does not take effect.
    **false**: not allowed. The **ip_whitelist** configuration takes effect. Access is allowed only for IP addresses specified in **ip_whitelist**.
  --endpoints.[N].mss_package.[N].cdn_identifier_header.key
    optional    string    body    Key field name in the request header
  --endpoints.[N].mss_package.[N].cdn_identifier_header.value
    optional    string    body    Value corresponding to the key in the request header.
  --endpoints.[N].mss_package.[N].delay_segment
    optional    integer    body    Playback delay, in seconds.
  --endpoints.[N].mss_package.[N].enable_access
    optional    boolean    body    When **mode** is set to **ONLY_OS**, this parameter specifies whether the output can pull streams from the origin server. The default value is **false**.
    **true**: allowed
    **false**: not allowed
  --endpoints.[N].mss_package.[N].encryption.encryption_method
    optional    string    body    Encryption mode.
  --endpoints.[N].mss_package.[N].encryption.http_headers.[N].key
    optional    string    body    Key field name in the request header
  --endpoints.[N].mss_package.[N].encryption.http_headers.[N].value
    optional    string    body    Value corresponding to the key in the request header.
  --endpoints.[N].mss_package.[N].encryption.key_rotation_interval_seconds
    optional    integer    body    Key cache time. If the key remains unchanged, the data is cached for seven days by default.
  --endpoints.[N].mss_package.[N].encryption.level
    optional    string    body    The options are as follows:
    - **content**: One channel corresponds to one key.
    - **profile**: One bitrate corresponds to one key.
    
    Default value: **content**
  --endpoints.[N].mss_package.[N].encryption.request_mode
    optional    string    body    request mode。
    
    value：
    * direct_http：HTTP(S) DRM。
    * functiongraph_proxy：Use FunctionGraph to visit DRM。
  --endpoints.[N].mss_package.[N].encryption.resource_id
    optional    string    body    DRM content ID generated by the customer.
  --endpoints.[N].mss_package.[N].encryption.speke_version
    optional    string    body    drm speke version, only support 1.0
  --endpoints.[N].mss_package.[N].encryption.system_ids.[N]
    optional    array<string>    body    Enumerated value of **system_id**.
  --endpoints.[N].mss_package.[N].encryption.url
    optional    string    body    DRM address for obtaining a key.
  --endpoints.[N].mss_package.[N].encryption.urn
    optional    string    body    The functiongraph_proxy request mode requires the functiongraph urn.
  --endpoints.[N].mss_package.[N].ext_args
    optional    object    body    Other additional parameters
  --endpoints.[N].mss_package.[N].id
    optional    string    body    Unique package ID.
  --endpoints.[N].mss_package.[N].ip_whitelist
    optional    string    body    Whitelist of IP addresses that can pull streams from the origin server when **mode** is set to **ONLY_OS**.
  --endpoints.[N].mss_package.[N].manifest_name
    optional    string    body    Name of the index file of the output.
    Default value: **index**
    Length: 0–128 characters
    Character set: letters, digits, hyphens (-), periods (.), and underscores (_). Paths with slashes (/) are not allowed.
  --endpoints.[N].mss_package.[N].manifest_selection.max_video_bandwidth
    optional    integer    body    Maximum bit rate for video bit rate filtering
  --endpoints.[N].mss_package.[N].manifest_selection.min_video_bandwidth
    optional    integer    body    Minimum bit rate for video bit rate filtering
  --endpoints.[N].mss_package.[N].manifest_selection.stream_order
    optional    string    body    Stream Sorting Mode
  --endpoints.[N].mss_package.[N].origin_domain_master
    optional    string    body    Origin domain name – Primary region
    Same as **CreateOttChannelInfoReq.region**
    Regular expression: ^(\[a-zA-Z0-9]([a-zA-Z0-9\-]{0,61}[a-zA-Z0-9])?\.){2,}[a-zA-Z]{2,16}$
    Maximum length: 255 characters
  --endpoints.[N].mss_package.[N].origin_domain_slave
    optional    string    body    Origin domain name – Standby region
  --endpoints.[N].mss_package.[N].playlist_window_seconds
    optional    integer    body    Total output segment duration of a channel. The value is the output segment duration multiplied by the number of segments. There are at least three returned segments.
    
    Unit: second. Value range: 0–86,400 (value of converting 24 hours to seconds)
  --endpoints.[N].mss_package.[N].request_args.live.[N].delay
    optional    string    body    Delay field
  --endpoints.[N].mss_package.[N].request_args.live.[N].unit
    optional    string    body    Unit
  --endpoints.[N].mss_package.[N].request_args.record.[N].end_time
    optional    string    body    End time
  --endpoints.[N].mss_package.[N].request_args.record.[N].format
    optional    string    body    Format
  --endpoints.[N].mss_package.[N].request_args.record.[N].start_time
    optional    string    body    Start time
  --endpoints.[N].mss_package.[N].request_args.record.[N].unit
    optional    string    body    Unit
  --endpoints.[N].mss_package.[N].request_args.timeshift.[N].back_time
    optional    string    body    Time shifting duration field name
  --endpoints.[N].mss_package.[N].request_args.timeshift.[N].unit
    optional    string    body    Unit
  --endpoints.[N].mss_package.[N].segment_duration_seconds
    optional    integer    body    Output segment duration of a channel. This parameter is mandatory.
    
    Unit: second. The value ranges from **1** to **10**.
  --endpoints.[N].mss_package.[N].slave_url
    optional    string    body    Custom streaming URL, including the method, domain name, and path.
  --endpoints.[N].mss_package.[N].stream_selection.[N].key
    optional    string    body    Parameter used for bitrate filtering in a streaming URL.
  --endpoints.[N].mss_package.[N].stream_selection.[N].max_bandwidth
    optional    integer    body    Maximum bitrate, in bit/s.
    Value range: 0-104,857,600 (100 Mbit/s)
  --endpoints.[N].mss_package.[N].stream_selection.[N].min_bandwidth
    optional    integer    body    Minimum bitrate, in bit/s.
    Value range: 0-104,857,600 (100 Mbit/s)
  --endpoints.[N].mss_package.[N].url
    optional    string    body    Streaming URL customized by the customer, including the method, domain name, path, and parameters.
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
  --mode
    optional    string    body    Channel Mode.
    - **ADD_CDN**: One-stop service, with the origin server and CDN bound together (default).
    - **ONLY_OS**: Independent origin server service, with the CDN decoupled from the origin server.
  --name
    optional    string    body    Channel name. This parameter is optional.
  --region
    optional    string    body    This field is valid when mode is set to ONLY_OS, indicating the region where the channel is located.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Live CreateOttChannelInfo/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Live CreateOttChannelInfo/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "app_name": "live",
    "domain": "www.huaweiott.pushdomain.com",
    "encoder_settings": [
      {
        "template_id": "string"
      }
    ],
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
    "endpoints": [
      {
        "dash_package": [
          {
            "ad_marker": "xml+bin",
            "ads": {},
            "allow_all_ip_access": true,
            "cdn_identifier_header": {
              "key": "string",
              "value": "string"
            },
            "enable_access": true,
            "encryption": {
              "encryption_method": "SAMPLE-AES",
              "http_headers": [
                {
                  "key": "string",
                  "value": "string"
                }
              ],
              "key_rotation_interval_seconds": 0,
              "level": "content",
              "request_mode": "direct_http",
              "resource_id": "string",
              "speke_version": 1,
              "system_ids": [
                {}
              ],
              "url": "string",
              "urn": "string"
            },
            "ext_args": {},
            "id": "374e48f3ce",
            "ip_whitelist": "string",
            "manifest_name": "string",
            "manifest_selection": {
              "max_video_bandwidth": 0,
              "min_video_bandwidth": 0,
              "stream_order": "ORIGINAL"
            },
            "min_buffer_time": 0,
            "minimum_update_period": 0,
            "origin_domain_master": "string",
            "origin_domain_slave": "string",
            "playlist_window_seconds": 0,
            "request_args": {
              "live": [
                {
                  "delay": "string",
                  "unit": "string"
                }
              ],
              "record": [
                {
                  "end_time": "string",
                  "format": "string",
                  "start_time": "string",
                  "unit": "string"
                }
              ],
              "timeshift": [
                {
                  "back_time": "string",
                  "unit": "string"
                }
              ]
            },
            "segment_duration_seconds": 0,
            "slave_url": "string",
            "stream_selection": [
              {
                "key": "your.pull.domain.com/ott/test.manifest",
                "max_bandwidth": 0,
                "min_bandwidth": 0
              }
            ],
            "suggested_presentation_delay": 0,
            "url": "your.pull.domain.com/ott/test/index.mpd"
          }
        ],
        "hls_package": [
          {
            "ad_marker": [
              {}
            ],
            "ads": {},
            "allow_all_ip_access": true,
            "cdn_identifier_header": {
              "key": "string",
              "value": "string"
            },
            "enable_access": true,
            "encryption": {
              "encryption_method": "SAMPLE-AES",
              "http_headers": [
                {
                  "key": "string",
                  "value": "string"
                }
              ],
              "key_rotation_interval_seconds": 0,
              "level": "content",
              "request_mode": "direct_http",
              "resource_id": "string",
              "speke_version": 1,
              "system_ids": [
                {}
              ],
              "url": "string",
              "urn": "string"
            },
            "ext_args": {},
            "hls_version": "string",
            "id": "374e48f3ce",
            "ip_whitelist": "string",
            "manifest_name": "string",
            "manifest_selection": {
              "max_video_bandwidth": 0,
              "min_video_bandwidth": 0,
              "stream_order": "ORIGINAL"
            },
            "origin_domain_master": "string",
            "origin_domain_slave": "string",
            "playlist_window_seconds": 0,
            "request_args": {
              "live": [
                {
                  "delay": "string",
                  "unit": "string"
                }
              ],
              "record": [
                {
                  "end_time": "string",
                  "format": "string",
                  "start_time": "string",
                  "unit": "string"
                }
              ],
              "timeshift": [
                {
                  "back_time": "string",
                  "unit": "string"
                }
              ]
            },
            "segment_duration_seconds": 0,
            "slave_url": "string",
            "stream_selection": [
              {
                "key": "your.pull.domain.com/ott/test.manifest",
                "max_bandwidth": 0,
                "min_bandwidth": 0
              }
            ],
            "url": "your.pull.domain.com/ott/test/index.m3u8"
          }
        ],
        "mss_package": [
          {
            "allow_all_ip_access": true,
            "cdn_identifier_header": {
              "key": "string",
              "value": "string"
            },
            "delay_segment": 0,
            "enable_access": true,
            "encryption": {
              "encryption_method": "SAMPLE-AES",
              "http_headers": [
                {
                  "key": "string",
                  "value": "string"
                }
              ],
              "key_rotation_interval_seconds": 0,
              "level": "content",
              "request_mode": "direct_http",
              "resource_id": "string",
              "speke_version": 1,
              "system_ids": [
                {}
              ],
              "url": "string",
              "urn": "string"
            },
            "ext_args": {},
            "id": "374e48f3ce",
            "ip_whitelist": "string",
            "manifest_name": "string",
            "manifest_selection": {
              "max_video_bandwidth": 0,
              "min_video_bandwidth": 0,
              "stream_order": "ORIGINAL"
            },
            "origin_domain_master": "string",
            "origin_domain_slave": "string",
            "playlist_window_seconds": 0,
            "request_args": {
              "live": [
                {
                  "delay": "string",
                  "unit": "string"
                }
              ],
              "record": [
                {
                  "end_time": "string",
                  "format": "string",
                  "start_time": "string",
                  "unit": "string"
                }
              ],
              "timeshift": [
                {
                  "back_time": "string",
                  "unit": "string"
                }
              ]
            },
            "segment_duration_seconds": 0,
            "slave_url": "string",
            "stream_selection": [
              {
                "key": "your.pull.domain.com/ott/test.manifest",
                "max_bandwidth": 0,
                "min_bandwidth": 0
              }
            ],
            "url": "your.pull.domain.com/ott/test.manifest"
          }
        ]
      }
    ],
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
    },
    "mode": "ADD_CDN",
    "name": "ChannelName",
    "record_settings": {
      "rollingbuffer_duration": 0
    },
    "region": "string",
    "state": "ON"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Live CreateOttChannelInfo/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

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

### Successful response example (HTTP 201)

```json
{
  "app_name": "ott",
  "domain": "push.testott.hls.com",
  "id": "test",
  "result_code": "LIVE.100000000",
  "result_msg": "SUCCESS",
  "sources": [
    {
      "bitrate": 1024,
      "height": 100,
      "url": "rtmp://push.testott.hls.com/ott/test_1024?request_source=ott\u0026channel_id=test",
      "width": 100
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "app_name": "ott",
  "domain": "push.testott.hls.com",
  "id": "test",
  "result_code": "LIVE.100011001",
  "result_msg": "output url pull.testott.hls.com/ott/test/index.m3u8 is exist"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
