# CreateProtocolConfig

Provides the function to create a Generic-Protocol configuration, which is only supported by the enterprise edition whitelist.

- Service: IoTDA (IoTDA)
- API Version: v5
- Request: `POST /v5/iot/{{project_id}}/protocol-configs`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --Instance-Id
    optional    string    header    **Parameter description**: instance ID. This is the unique identifier of each instance under physical multi-tenancy. It is recommended to carry this parameter. You must carry this parameter when using the professional edition. You can view the current instance ID on the Overview page of the IoTDA console. For details, see [[Viewing Instance Details](https://support.huaweicloud.com/usermanual-iothub/iot_01_0079.html#section1)](tag:hws) [[Viewing Instance Details](https://support.huaweicloud.com/intl/zh-cn/usermanual-iothub/iot_01_0079.html#section1)](tag:hws_hk).
  --Sp-Auth-Token
    optional    string    header    **Parameter description**: SP user token. Obtain the SP user token by calling the IoBPS service.
  --Stage-Auth-Token
    optional    string    header    **Parameter description**: Stage user token, only provided to IoStage service.
  --codec_mode
    required    string    body    **Parameter description**: Codec type.
    **Value**:
    - FGS: The codec plug-in is deployed to FunctionGraph as a function.
    - PLUGIN: The codec plug-in is deployed to IoTDA as an OSGi plug-in. To use this mode, submit a service ticket to contact technical support.
  --port
    required    integer    body    **Parameter description**: port number configured for the generic protocol.
  --protocol_type
    required    string    body    **Parameter description**: protocol type.
    **Value**:
    - TCP (general TCP access).
  --description
    optional    string    body    **Parameter description**: description of the generic protocol.
    **Value**: The value can contain a maximum of 2,048 characters. Only letters, digits, and special characters (_?'#().,&%@!-) are allowed.
  --frame_decode_configs.[N].adjustment_length
    optional    integer    body    **Parameter description**: value of the adjustment length field. This parameter is optional when the segmentation rule is FIELD_LENGTH.
  --frame_decode_configs.[N].delimiter
    optional    string    body    **Parameter description**: delimiter, in hex string format. This parameter is mandatory when the segmentation rule is DELIMITER.
  --frame_decode_configs.[N].field_length
    optional    integer    body    **Parameter description**: number of bytes occupied by the specified length field. This parameter is mandatory when the segmentation rule is FIELD_LENGTH.
  --frame_decode_configs.[N].field_offset
    optional    integer    body    **Parameter description**: start position (offset) of the specified length field in the data packet. This parameter is mandatory when the segmentation rule is FIELD_LENGTH.
  --frame_decode_configs.[N].fixed_frame_length
    optional    integer    body    **Parameter description**: fixed length of a single frame. This parameter is mandatory when the segmentation rule is FIXED_LENGTH.
  --frame_decode_configs.[N].frame_decode_type
    optional    string    body    **Parameter description**: packet segmentation and reassembly rule.
    **Value**:
    - DELIMITER: Data packets are split or combined using specific delimiters (such as commas and newline characters).
    - FIXED_LENGTH: Each frame of data is split or combined based on a fixed byte length.
    - FIELD_LENGTH: The length of each frame is variable. Data packets are split or combined based on the length field carried in the packets.
  --frame_decode_configs.[N].initial_bytes
    optional    string    body    **Parameter description**: start character, in hex string format. This parameter is optional when the segmentation rule is FIXED_LENGTH.
  --frame_decode_configs.[N].initial_bytes_to_strip
    optional    integer    body    **Parameter description**: number of bytes to be removed from the data packet after decoding. Generally, this parameter is used to remove the length field and retain only the data content. This parameter is optional when the segmentation rule is FIELD_LENGTH.
  --frame_decode_configs.[N].max_frame_length
    optional    integer    body    **Parameter description**: maximum length of a single frame. This parameter is mandatory when the segmentation rule is DELIMITER|FIELD_LENGTH.
  --func_urn
    optional    string    body    **Parameter description**: Uniform Resource Name (URN) of a function, which uniquely identifies the function. It is the address of the function that uses FGS for encoding and decoding.
    **Value**: The value can contain a maximum of 256 characters. Only letters, digits, underscores (_), hyphens (-), and colons (:) are allowed.
  --keepalive_timeout
    optional    integer    body    **Parameter description**: connection idle timeout, in seconds.
  --ssl_enable
    optional    boolean    body    **Parameter description**: whether to enable TLS encrypted transmission.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IoTDA CreateProtocolConfig --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IoTDA CreateProtocolConfig --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "codec_mode": "string",
    "description": "tcp protocol",
    "frame_decode_configs": [
      {
        "adjustment_length": 8,
        "delimiter": "02",
        "field_length": 8,
        "field_offset": 2,
        "fixed_frame_length": 20,
        "frame_decode_type": "DELIMITER",
        "initial_bytes": "02",
        "initial_bytes_to_strip": 2,
        "max_frame_length": 200
      }
    ],
    "func_urn": "urn:fss:cn-north-5:d92d9c5eb8e347b5bb31ecfe5bc0c4e1:function:default:mqtt_auth:latest",
    "keepalive_timeout": 600,
    "port": 6886,
    "protocol_type": "string",
    "ssl_enable": true
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud IoTDA CreateProtocolConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  protocol_id
    string    **Parameter description**: ID of the generic-protocol configuration.
  port
    integer    **Parameter description**: port number configured for the generic protocol.
  keepalive_timeout
    integer    **Parameter description**: connection idle timeout, in seconds.
  protocol_type
    string    **Parameter description**: protocol type.
    **Value**:
    - TCP (general TCP access).
  description
    string    **Parameter description**: description of the generic protocol.
    **Value**: The value can contain a maximum of 2,048 characters. Only letters, digits, and special characters (_?'#().,&%@!-) are allowed.
  ssl_enable
    boolean    **Parameter description**: whether to enable TLS encrypted transmission.
  frame_decode_configs.[N].frame_decode_type
    string    **Parameter description**: packet segmentation and reassembly rule.
    **Value**:
    - DELIMITER: Data packets are split or combined using specific delimiters (such as commas and newline characters).
    - FIXED_LENGTH: Each frame of data is split or combined based on a fixed byte length.
    - FIELD_LENGTH: The length of each frame is variable. Data packets are split or combined based on the length field carried in the packets.
  frame_decode_configs.[N].max_frame_length
    integer    **Parameter description**: maximum length of a single frame. This parameter is mandatory when the segmentation rule is DELIMITER|FIELD_LENGTH.
  frame_decode_configs.[N].delimiter
    string    **Parameter description**: delimiter, in hex string format. This parameter is mandatory when the segmentation rule is DELIMITER.
  frame_decode_configs.[N].fixed_frame_length
    integer    **Parameter description**: fixed length of a single frame. This parameter is mandatory when the segmentation rule is FIXED_LENGTH.
  frame_decode_configs.[N].field_offset
    integer    **Parameter description**: start position (offset) of the specified length field in the data packet. This parameter is mandatory when the segmentation rule is FIELD_LENGTH.
  frame_decode_configs.[N].field_length
    integer    **Parameter description**: number of bytes occupied by the specified length field. This parameter is mandatory when the segmentation rule is FIELD_LENGTH.
  frame_decode_configs.[N].initial_bytes
    string    **Parameter description**: start character, in hex string format. This parameter is optional when the segmentation rule is FIXED_LENGTH.
  frame_decode_configs.[N].adjustment_length
    integer    **Parameter description**: value of the adjustment length field. This parameter is optional when the segmentation rule is FIELD_LENGTH.
  frame_decode_configs.[N].initial_bytes_to_strip
    integer    **Parameter description**: number of bytes to be removed from the data packet after decoding. Generally, this parameter is used to remove the length field and retain only the data content. This parameter is optional when the segmentation rule is FIELD_LENGTH.
  codec_mode
    string    **Parameter description**: Codec type.
    **Value**:
    - FGS: The codec plug-in is deployed to FunctionGraph as a function.
    - PLUGIN: The codec plug-in is deployed to IoTDA as an OSGi plug-in. To use this mode, submit a service ticket to contact technical support.
  func_urn
    string    **Parameter description**: Uniform Resource Name (URN) of a function, which uniquely identifies the function. It is the address of the function that uses FGS for encoding and decoding.
    **Value**: The value can contain a maximum of 256 characters. Only letters, digits, underscores (_), hyphens (-), and colons (:) are allowed.
  create_time
    string    **Parameter description**: time when the custom authentication is queried in the IoT platform. The value is in the format of yyyyMMdd'T'HHmmss'Z', for example, **20151212T121212Z**.
  update_time
    string    **Parameter description**: updated time when the custom authentication is queried in the IoT platform. The value is in the format of yyyyMMdd'T'HHmmss'Z', for example, **20151212T121212Z**.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "codec_mode": "FGS",
  "create_time": "20231031T070547Z",
  "description": "tcp protocol",
  "frame_decode_configs": [
    {
      "delimiter": "]",
      "frame_decode_type": "DELIMITER",
      "max_frame_length": 200
    }
  ],
  "func_urn": "urn:fss:cn-north-5:d92d9c5eb8e347b5bb31ecfe5bc0c4e1:function:default:mqtt_auth:latest",
  "keepalive_timeout": 600,
  "port": 6886,
  "protocol_id": "9739d740-4da1-46e1-8075-77145265cd92",
  "protocol_type": "TCP",
  "ssl_enable": true,
  "update_time": "20231031T070547Z"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
