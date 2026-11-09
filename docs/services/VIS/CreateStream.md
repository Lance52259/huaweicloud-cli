# CreateStream

该接口用于创建视频流。包括RTMP以及HTTP-FLV类型视频流。
- 创建RTMP视频流时，用户可根据实际需求选择是否配置秘钥，如果配置了秘钥，则进行RTMP推流时需要提供认证Token。如果不配置该参数，则推流时不需要进行认证。
- 创建HTTP-FLV视频流时，需要HTTP-FLV视频流的拉流地址，且地址必须是http或https协议的合法URL。

自定义流名称只能使用英文字母a~z，A-Z）、数字（0~9）以及连接符（-、_），连接符（-、__）不能连续出现、不能单独注册，也不能放在开头和结尾。长度不低于 8，不超过128个字符。


- 云服务：VIS（VIS）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/streams`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Project-Id
    optional    string    header    使用AK/SK方式认证时必选，携带项目ID信息。
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
  --access_type
    required    string    body    视频接入类型，当前支持HTTP-FLV和RTMP协议，不区分大小写。
  --encode_type
    required    string    body    视频流编码格式，当前支持H264，不区分大小写。
  --name
    required    string    body    自定义流名称只能使用英文字母a~z，A-Z）、数字（0~9）以及连接符（-、_），连接符（-、__）不能连续出现、不能单独注册，也不能放在开头和结尾。长度不低于 8，不超过128个字符。
  --access_key
    optional    string    body    当视频类型为HTTP-FLV时，不需要该参数。视频接入类型是RTMP时，该参数表示秘钥access_key，用户可根据自己实际需求选择是否配置。如果配置了秘钥access_key，则进行RTMP推流时需要提供认证Token。这里的秘钥access_key由[创建AK/SK凭证](https://support.huaweicloud.com/api-vis/CreateAkskCertificate.html)接口生成。配置了秘钥access_key后，在推流时，需要在原始推流地址后面加上若干查询参数，作为推流认证信息,具体请参见[推流鉴权规则](https://support.huaweicloud.com/usermanual-vis/vis_02_0012.html)。如果不配置该参数，表示不提供access_key，则推流时不需要进行认证。
  --description
    optional    string    body    视频流的描述信息，可填字符串最大长度为500。
  --share_type
    optional    string    body    视频流共享类型。
    - PRIVATE：非共享。
    - PUBLIC：共享。
    
    不填时默认为PRIVATE，不区分大小写。当值为PRIVATE，用户在拉取视频时会鉴权，拉流时必须在请求头中添加X-Auth-Token，值为创建视频流的用户的Token。拉流地址参考[获取视频流地址](https://support.huaweicloud.com/api-vis/ListStreamsAddresses.html)。
  --tag.[N].key
    optional    string    body    标签的键。最大长度为36个UNICODE字符（一-鿿），可以包含大小写字母、数字、中划线（-）或者下划线（_），不能包含其他的特殊字符。
  --tag.[N].value
    optional    string    body    标签的值。最大长度为43个UNICODE字符（一-鿿），可以包含大小写字母、数字、点（.）、中划线（-）或者下划线（_），不能包含其他的特殊字符，也可以为空字符串。
  --url
    optional    string    body    当视频类型为RTMP协议时，不需要该参数。当视频类型为HTTP-FLV协议时，该参数必填，表示HTTP-FLV协议视频流的拉流地址。该地址必须是http或https协议的合法URL，格式要求以“http://”或“https://”开头的字符串，例如“http://xxxx.xxx”。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud VIS CreateStream --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VIS CreateStream --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "access_key": "ALKJOWLKJSDNFGO******KSJDF",
    "access_type": "RTMP",
    "description": "",
    "encode_type": "H264",
    "name": "RTMP******",
    "share_type": "PUBLIC",
    "tag": [
      {
        "key": "group",
        "value": "number1"
      }
    ],
    "url": "https://xxxxxxxx.com/live"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud VIS CreateStream --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  stream_id
    string    视频流ID。
  name
    string    视频流的名称。
  encode_type
    string    视频流编码格式。
  access_type
    string    视频接入类型。
  access_key
    string    RTMP视频流的密钥。接入类型（access_type）为RTMP时，才有该参数。
  url
    string    HTTP-FLV视频流的拉流地址。接入类型（access_type）为HTTP-FLV时，才有该参数。
  share_type
    string    视频流共享类型。
  state
    string    视频流状态。
    - ACTIVE：表示已激活。
    - STOPPED：表示已停用。
    
    默认为STOPPED。
  created_at
    number    视频流创建时间，UTC时间，格式为：YYYY-MM-DDTHH:MM:SSZ。
  updated_at
    number    视频流更新时间，UTC时间，格式为：YYYY-MM-DDTHH:MM:SSZ。
  description
    string    视频流描述信息。
  tag.[N].key
    string    标签的键。最大长度为36个UNICODE字符（一-鿿），可以包含大小写字母、数字、中划线（-）或者下划线（_），不能包含其他的特殊字符。
  tag.[N].value
    string    标签的值。最大长度为43个UNICODE字符（一-鿿），可以包含大小写字母、数字、点（.）、中划线（-）或者下划线（_），不能包含其他的特殊字符，也可以为空字符串。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "access_key": "ALKJOWLKJSDNFGO******KSJDF",
  "access_type": "RTMP",
  "created_at": "2018-06-12T13:00:01Z",
  "description": "",
  "encode_type": "H264",
  "name": "stream_test1",
  "share_type": "PUBLIC",
  "state": "STOPPED",
  "stream_id": "stream-0BOPSRsT",
  "tag": [
    {
      "key": "group",
      "value": "number1"
    }
  ],
  "updated_at": "2018-06-12T13:00:01Z"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "VIS.0005",
  "error_msg": "Invalid request parameter, url can not be null or empty when access type is HTTP-FLV."
}
```

## 常见错误码

该云服务暂无内置错误码数据。
