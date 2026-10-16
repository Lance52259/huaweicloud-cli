# CreateCollectionRecord

创建数据包导入任务

- 云服务：Octopus（Octopus）
- 接口版本：v2
- 请求方式：`POST /v1.0/{{project_id}}/data/import-records`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --agreement_confirm
    required    boolean    body    是否同意协议，必须为true
  --ak
    required    string    body    ak值，大写英文字母或数字，长度为20位
  --packages.[N]
    required    array<string>    body    数据包名列表，最多10个数据包
  --path
    required    string    body    数据包路径，路径长度不超过255位
  --sk
    required    string    body    sk值，英文字母或数字，长度为40位
  --type
    required    string    body    传输方式
  --workspace_id
    required    string    body    工作空间id
  --desensitize_processor_config.envs.[N].key
    optional    string    body    环境变量键，不能重复，配置环境变量时此项必填
  --desensitize_processor_config.envs.[N].value
    optional    string    body    环境变量值，配置环境变量时此项必填
  --desensitize_processor_config.processor_id
    optional    integer    body    算子id，配置算子时此项必填
  --desensitize_processor_config.resource_spec
    optional    string    body    资源规格，配置算子时此项必填，示例：1Core_4GiB。具体获取方式可参考“查询可用资源规格“接口
  --opendata_processor_config.envs.[N].key
    optional    string    body    环境变量键，不能重复，配置环境变量时此项必填
  --opendata_processor_config.envs.[N].value
    optional    string    body    环境变量值，配置环境变量时此项必填
  --opendata_processor_config.processor_id
    optional    integer    body    算子id，配置算子时此项必填
  --opendata_processor_config.resource_spec
    optional    string    body    资源规格，配置算子时此项必填，示例：1Core_4GiB。具体获取方式可参考“查询可用资源规格“接口
```

## 请求示例

1. 执行 `hcloud Octopus CreateCollectionRecord --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Octopus CreateCollectionRecord --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "agreement_confirm": true,
    "ak": "value",
    "desensitize_processor_config": {
      "envs": [
        {
          "key": "value",
          "value": "value"
        }
      ],
      "processor_id": 1,
      "resource_spec": "value"
    },
    "opendata_processor_config": {
      "envs": [
        {
          "key": "value",
          "value": "value"
        }
      ],
      "processor_id": 1,
      "resource_spec": "value"
    },
    "packages": [
      {}
    ],
    "path": "value",
    "sk": "value",
    "type": "value",
    "workspace_id": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud Octopus CreateCollectionRecord --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  meta_info
    string    -
  meta_info.current_time
    string    请求时间，UTC时间格式，时间为UTC标准时间
  payload
    string    实际返回信息
  payload.item
    string    创建的导入任务id
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "meta_info": {
    "current_time": "string"
  },
  "payload": {
    "item": "string"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
