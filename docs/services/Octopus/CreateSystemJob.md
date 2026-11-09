# CreateSystemJob

创建内部作业

- 云服务：Octopus（Octopus）
- 接口版本：v2
- 请求方式：`POST /v1.0/{{project_id}}/data/system-jobs`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --type
    required    string    body    作业类型
  --workspace_id
    required    string    body    工作空间id
  --frame_extract_config
    optional    string    body    抽帧作业参数，作业类型是FRAME_EXTRACT时该字段必填
  --frame_extract_config.data_id
    optional    string    body    数据包id，以DPK开头，加7-13位数字
  --frame_extract_config.dataset_id
    optional    string    body    抽帧结果放入的数据集id
  --frame_extract_config.end
    optional    integer    body    抽帧结束时间，UTC标准时间毫秒时间戳
  --frame_extract_config.interval
    optional    integer    body    抽帧间隔，单位毫秒
  --frame_extract_config.start
    optional    integer    body    抽帧开始时间，UTC标准时间毫秒时间戳
  --frame_extract_config.topics.[N]
    optional    array<string>    body    抽帧topic列表，仅限对应数据包内lidar和camera类型的topic，最多10个
  --frame_extract_config.warehouse_id
    optional    string    body    抽帧结果放入的数据仓库id
  --scenario_mining_req
    optional    string    body    场景挖掘作业参数，作业类型是SCENARIO_AUTO_MINING时该字段必填
  --scenario_mining_req.data_id
    optional    string    body    以DPK开头，加7-13位数字
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Octopus CreateSystemJob --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Octopus CreateSystemJob --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "frame_extract_config": {
      "data_id": "string",
      "dataset_id": "string",
      "end": 0,
      "interval": 0,
      "start": 0,
      "topics": [
        {}
      ],
      "warehouse_id": "string"
    },
    "scenario_mining_req": {
      "data_id": "string"
    },
    "type": "SCENARIO_AUTO_MINING(场景挖掘)",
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
hcloud Octopus CreateSystemJob --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  payload
    string    实际返回信息
  payload.item
    integer    资源id
  meta_info
    string    元数据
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
    "item": 0
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
