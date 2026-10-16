# SetVideo

实例视频设置。
调用此api的前提条件是租户需要先购买koophone云手机实例。
使用该接口可以设置实例每一个清晰度对应的码率和出流的帧率。

- 云服务：KooPhone（KooPhone）
- 接口版本：v1
- 请求方式：`PUT /v1/instances/video-setting`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --instance_ids.[N]
    required    array<string>    body    实例列表
  --instance_settings.[N].encoding_type
    required    string    body    编码类型，枚举值:H264/H265,注意这两个参数都必须有，配合network_type必填的3种参数共6种组合，详细先看请求示例
  --instance_settings.[N].network_type
    required    string    body    网络类型，枚举值：MOBILE_NETWORK/WIFI/WIRED，注意这三个参数都必须有，配合encoding_type必填的2种参数共6种组合，详细先看请求示例
  --instance_settings.[N].video_spec_groups.[N].definition_1080P.code_rate
    required    integer    body    码率，单位kbps，值范围0-10000，需要是100的倍数
  --instance_settings.[N].video_spec_groups.[N].definition_1080P.fps
    required    integer    body    帧率，单位fps，可选 30 ,60
  --instance_settings.[N].video_spec_groups.[N].definition_540P.code_rate
    required    integer    body    码率，单位kbps，值范围0-10000，需要是100的倍数
  --instance_settings.[N].video_spec_groups.[N].definition_540P.fps
    required    integer    body    帧率，单位fps，可选 30 ,60
  --instance_settings.[N].video_spec_groups.[N].definition_720P.code_rate
    required    integer    body    码率，单位kbps，值范围0-10000，需要是100的倍数
  --instance_settings.[N].video_spec_groups.[N].definition_720P.fps
    required    integer    body    帧率，单位fps，可选 30 ,60
```

## 请求示例

1. 执行 `hcloud KooPhone SetVideo --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud KooPhone SetVideo --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "instance_ids": [
      {}
    ],
    "instance_settings": [
      {
        "encoding_type": "value",
        "network_type": "value",
        "video_spec_groups": [
          {
            "definition_1080P": {
              "code_rate": 1,
              "fps": 1
            },
            "definition_540P": {
              "code_rate": 1,
              "fps": 1
            },
            "definition_720P": {
              "code_rate": 1,
              "fps": 1
            }
          }
        ]
      }
    ]
  }
}
```

```bash
hcloud KooPhone SetVideo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  error_code
    string    响应码，KOOPHONE.API.0001，数字递增
  error_msg
    string    响应描述
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "error_code": "0",
  "error_msg": "ok"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
