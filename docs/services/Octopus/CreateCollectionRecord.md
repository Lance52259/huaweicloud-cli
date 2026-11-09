# CreateCollectionRecord

创建数据包导入任务

- 云服务：Octopus（Octopus）
- 接口版本：v2
- 请求方式：`POST /v1.0/{{project_id}}/data/import-records`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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
  --desensitize_processor_config
    optional    string    body    脱敏处理任务
  --desensitize_processor_config.envs.[N].key
    optional    string    body    环境变量键，不能重复，配置环境变量时此项必填
  --desensitize_processor_config.envs.[N].value
    optional    string    body    环境变量值，配置环境变量时此项必填
  --desensitize_processor_config.processor_id
    optional    integer    body    算子id，配置算子时此项必填
  --desensitize_processor_config.resource_spec
    optional    string    body    资源规格，配置算子时此项必填，示例：1Core_4GiB。具体获取方式可参考“查询可用资源规格“接口
  --opendata_processor_config
    optional    string    body    转opendata处理任务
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

1. **获取操作参数JSON骨架**

执行 `hcloud Octopus CreateCollectionRecord --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Octopus CreateCollectionRecord --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "agreement_confirm": true,
    "ak": "string",
    "desensitize_processor_config": {
      "envs": [
        {
          "key": "string",
          "value": "string"
        }
      ],
      "processor_id": 0,
      "resource_spec": "string"
    },
    "opendata_processor_config": {
      "envs": [
        {
          "key": "string",
          "value": "string"
        }
      ],
      "processor_id": 0,
      "resource_spec": "string"
    },
    "packages": [
      {}
    ],
    "path": "string",
    "sk": "string",
    "type": "OBS(对象存储)",
    "workspace_id": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Octopus CreateCollectionRecord --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  payload
    string    实际返回信息
  payload.item
    string    创建的导入任务id
  meta_info.current_time
    string    请求时间，UTC时间格式，时间为UTC标准时间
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
