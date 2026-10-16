# CreateEncryptTask

支持独立加密，包括创建、查询、删除独立加密任务。该API已废弃。

约束：
  - 只支持转码后的文件进行加密。
  - 加密的文件必须是m3u8或者mpd结尾的文件。


- 云服务：MPC（MPC）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/encryptions`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Project_Id
    optional    string    header    使用AK/SK方式认证时必选，携带项目ID信息, 与路径参数中的项目ID相同。
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
  --encryption.hls_encrypt.algorithm
    optional    string    body    加密算法。
    - AES-128-CTR
    - AES-128-CBC
    - SM4CBC
    
    默认值：AES-128-CTR
  --encryption.hls_encrypt.iv
    optional    string    body    初始向量，base64binary，随机数
  --encryption.hls_encrypt.key
    optional    string    body    内容加密秘钥
  --encryption.hls_encrypt.url
    optional    string    body    秘钥获取服务的地址
  --encryption.multidrm.content_id
    optional    string    body    唯一标识
  --encryption.multidrm.drm_list.[N]
    optional    array<string>    body    HLS视频加密控制参数。
    
    取值如下：
    - PLAYREADY
    - CHINA_DRM
    - WIDEVINE
  --encryption.multidrm.emi
    optional    integer    body    定义加密方式。
    
    取值如下：
    - 16418(AES-128,CBC)
    - 16420(AES-128,CTR)
    - 16422(SM4CBC)
  --encryption.multidrm.encrypt_audio
    optional    integer    body    音频加密开关。
    
    取值如下：
    - 0：标识音频不加密。
    - 1：标识音频加密。
    
    默认值：0。
    该参数只对dash有效。
  --encryption.multidrm.streaming_mode
    optional    string    body    定义数据流的类型，取值为DASH或HLS
  --encryption.preview_duration
    optional    integer    body    加密预览时长, 单位秒(S), 0 - preview_duration之间的内容不加密
  --input.bucket
    optional    string    body    OBS的bucket名称。
  --input.file_name
    optional    string    body    文件名，仅用于转封装指定输出名称。
    
    - 当指定了此参数时，输出的对象名为object/file_name 。
    - 当不指定此参数时，输出的对象名为object/xxx，其中xxx由MPC指定。
  --input.location
    optional    string    body    OBS桶所在的区域，且必须与使用的MPC区域保持一致。
  --input.object
    optional    string    body    OBS对象路径，遵守OSS Object定义。
    
    - 当用于指示input时,需要指定到具体对象。
    - 当用于指示output时, 只需指定到转码结果期望存放的路径。
  --output.bucket
    optional    string    body    OBS的bucket名称。
  --output.file_name
    optional    string    body    文件名，仅用于转封装指定输出名称。
    
    - 当指定了此参数时，输出的对象名为object/file_name 。
    - 当不指定此参数时，输出的对象名为object/xxx，其中xxx由MPC指定。
  --output.location
    optional    string    body    OBS桶所在的区域，且必须与使用的MPC区域保持一致。
  --output.object
    optional    string    body    OBS对象路径，遵守OSS Object定义。
    
    - 当用于指示input时,需要指定到具体对象。
    - 当用于指示output时, 只需指定到转码结果期望存放的路径。
  --user_data
    optional    string    body    用户自定义数据。
```

## 请求示例

1. 执行 `hcloud MPC CreateEncryptTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MPC CreateEncryptTask --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "encryption": {
      "hls_encrypt": {
        "algorithm": "value",
        "iv": "value",
        "key": "value",
        "url": "value"
      },
      "multidrm": {
        "content_id": "value",
        "drm_list": [
          {}
        ],
        "emi": 1,
        "encrypt_audio": 1,
        "streaming_mode": "value"
      },
      "preview_duration": 1
    },
    "input": {
      "bucket": "value",
      "file_name": "value",
      "location": "value",
      "object": "value"
    },
    "output": {
      "bucket": "value",
      "file_name": "value",
      "location": "value",
      "object": "value"
    },
    "user_data": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud MPC CreateEncryptTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

```text
  task_id
    string    加密任务Id
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "task_id": 100211
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "MPC.10202",
  "error_msg": "Invalid request parameter"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
