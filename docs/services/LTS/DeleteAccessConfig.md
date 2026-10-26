# DeleteAccessConfig

删除日志接入

- 云服务：LTS（LTS）
- 接口版本：v2
- 请求方式：`DELETE /v3/{{project_id}}/lts/access-config`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --access_config_id_list.[N]
    required    array<string>    body    日志接入ID列表
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud LTS DeleteAccessConfig --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud LTS DeleteAccessConfig --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "access_config_id_list": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud LTS DeleteAccessConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": [
    {
      "access_config_detail": {
        "black_paths": [
          "/wjy/hei/tesxxx",
          "/wjy/hei/tesxxx"
        ],
        "format": {
          "single": {
            "mode": "wildcard",
            "value": "1111"
          }
        },
        "paths": [
          "/wjy/tesxxx",
          "/wjy/texxx",
          "/wjyxxxxx"
        ],
        "windows_log_info": {
          "categorys": [
            "System",
            "Application",
            "Security",
            "Setup"
          ],
          "event_level": [
            "information",
            "warning",
            "error",
            "critical",
            "verbose"
          ],
          "time_offset": {
            "offset": 168,
            "unit": "hour"
          }
        }
      },
      "access_config_id": "aa58d29e-21a9-4761-ba16-8xxxxx",
      "access_config_name": "采集Wjyxxxxxt2",
      "access_config_tag": [
        {
          "key": "xxx",
          "value": "xxx"
        },
        {
          "key": "xxx1",
          "value": "xxx1"
        }
      ],
      "access_config_type": "AGENT",
      "create_time": 1635043645628,
      "host_group_info": {
        "host_group_id_list": [
          "de4dbed4-a3bc-4877-a7ee-0xxxxxx6"
        ]
      },
      "log_info": {
        "log_group_id": "9a7e2183-2d6d-4732-9a9b-e89xxxxx0",
        "log_group_name": "lts-groupxxxxxka",
        "log_stream_id": "c4de0538-53e6-41fd-b951-a8xxxxx58d7",
        "log_stream_name": "lts-topic-txxxxx"
      }
    }
  ],
  "total": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "LTS.1807",
  "error_msg": "Invalid access config id"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "LTS.0010",
  "error_msg": "The system encountered an internal error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
