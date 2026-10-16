# ExecuteDocument

执行自定义作业。

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`POST /v1/documents/{{document_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --document_id
    required    string    path    -
  --description
    optional    string    body    执行描述
  --document_type
    optional    string    body    执行的作业类型
  --parameters.[N].key
    optional    string    body    参数的key
  --parameters.[N].value
    optional    string    body    参数的value
  --sys_tags.[N].key
    optional    string    body    系统标签的key
  --sys_tags.[N].value
    optional    string    body    系统标签的value
  --target_parameter_name
    optional    string    body    速率控制模式下，批量执行对象的参数名
  --targets.[N].key
    optional    string    body    实例化执行目标的维度，枚举：InstanceValues，BatchValues
  --targets.[N].values.[N]
    optional    array<string>    body    根据target_parameter_name指定全局参数指定要执行的目标实例
  --version
    optional    string    body    作业版本号，若不传则默认为最新版本
```

## 请求示例

1. 执行 `hcloud COC ExecuteDocument --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud COC ExecuteDocument --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "description": "value",
    "document_type": "value",
    "parameters": [
      {
        "key": "value",
        "value": "value"
      }
    ],
    "sys_tags": [
      {
        "key": "value",
        "value": "value"
      }
    ],
    "target_parameter_name": "value",
    "targets": [
      {
        "key": "value",
        "values": [
          {}
        ]
      }
    ],
    "version": "value"
  },
  "path": {
    "document_id": "value"
  }
}
```

```bash
hcloud COC ExecuteDocument --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data
    string    **参数解释：**
     执行作业，系统返回的作业工单id。
    **取值范围：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": "EX20250701210145012xxxxxx"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
