# ListAccessConfig

查询日志接入列表

- 云服务：LTS（LTS）
- 接口版本：v2
- 请求方式：`POST /v3/{{project_id}}/lts/access-config-list`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --access_config_name_list.[N]
    optional    array<string>    body    接入配置名称列表
  --access_config_tag_list.[N].key
    optional    string    body    -
  --access_config_tag_list.[N].value
    optional    string    body    -
  --host_group_name_list.[N]
    optional    array<string>    body    主机组名称列表
  --log_group_name_list.[N]
    optional    array<string>    body    日志组名称列表
  --log_stream_name_list.[N]
    optional    array<string>    body    日志流名称列表
```

## 请求示例

1. 执行 `hcloud LTS ListAccessConfig --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud LTS ListAccessConfig --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "access_config_name_list": [
      {}
    ],
    "access_config_tag_list": [
      {
        "key": "value",
        "value": "value"
      }
    ],
    "host_group_name_list": [
      {}
    ],
    "log_group_name_list": [
      {}
    ],
    "log_stream_name_list": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud LTS ListAccessConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": [
    {
      "access_config_detail": {
        "containerNameRegex": "my",
        "excludeEnvs": {
          "h": "8"
        },
        "excludeK8sLabels": {
          "e": "5"
        },
        "excludeLabels": {
          "b": "2"
        },
        "format": {
          "single": {
            "mode": "system",
            "value": "1678969382000"
          }
        },
        "includeEnvs": {
          "g": "7"
        },
        "includeK8sLabels": {
          "d30": "4"
        },
        "includeLabels": {
          "a": "1"
        },
        "logEnvs": {
          "i": "9"
        },
        "logK8s": {
          "f": "6"
        },
        "logLabels": {
          "c": "3"
        },
        "namespaceRegex": "default",
        "pathType": "container_stdout",
        "paths": [],
        "podNameRegex": "abc",
        "stderr": false,
        "stdout": true
      },
      "access_config_id": "c3152f88-8b06-4f7f-bbbe-129512f49f87",
      "access_config_name": "myapinew322",
      "access_config_tag": [
        {
          "key": "my01",
          "value": "001"
        },
        {
          "key": "my02",
          "value": "002"
        }
      ],
      "access_config_type": "K8S_CCE",
      "binary_collect": false,
      "create_time": 1684467787996,
      "host_group_info": {
        "host_group_id_list": [
          "12b0bbd1-4eda-456b-a641-647aa66bdeab"
        ]
      },
      "log_info": {
        "log_group_id": "9575cb24-290c-478e-a5db-88d6d1dc513b",
        "log_group_name": "my-group",
        "log_stream_id": "3581bee9-8698-476e-a0ba-b0f310ed99cf",
        "log_stream_name": "lts-topic-api"
      },
      "log_split": false
    },
    {
      "access_config_detail": {
        "containerNameRegex": "my",
        "excludeEnvs": {
          "h": "8"
        },
        "excludeK8sLabels": {
          "e": "5"
        },
        "excludeLabels": {
          "b": "2"
        },
        "format": {
          "single": {
            "mode": "system",
            "value": "1678969382000"
          }
        },
        "includeEnvs": {
          "g": "7"
        },
        "includeK8sLabels": {
          "d": "4",
          "d1": "4",
          "d10": "4",
          "d11": "4",
          "d12": "4",
          "d13": "4",
          "d14": "4",
          "d15": "4",
          "d16": "4",
          "d17": "4",
          "d18": "4",
          "d2": "4",
          "d3": "4",
          "d4": "4",
          "d5": "4",
          "d6": "4",
          "d7": "4",
          "d8": "4",
          "d9": "4"
        },
        "includeLabels": {
          "a": "1"
        },
        "logEnvs": {
          "i": "9"
        },
        "logK8s": {
          "f": "6"
        },
        "logLabels": {
          "c": "3"
        },
        "namespaceRegex": "default",
        "pathType": "container_stdout",
        "paths": [],
        "podNameRegex": "abc",
        "stderr": false,
        "stdout": true
      },
      "access_config_id": "550cd738-7b16-4724-9c59-aba61bf16528",
      "access_config_name": "myapinew32",
      "access_config_tag": [
        {
          "key": "my01",
          "value": "001"
        },
        {
          "key": "my02",
          "value": "002"
        }
      ],
      "access_config_type": "K8S_CCE",
      "binary_collect": false,
      "create_time": 1684463134956,
      "host_group_info": {
        "host_group_id_list": [
          "12b0bbd1-4eda-456b-a641-647aa66bdeab"
        ]
      },
      "log_info": {
        "log_group_id": "9575cb24-290c-478e-a5db-88d6d1dc513b",
        "log_group_name": "my-group",
        "log_stream_id": "3581bee9-8698-476e-a0ba-b0f310ed99cf",
        "log_stream_name": "lts-topic-api"
      },
      "log_split": false
    }
  ],
  "total": 2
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
