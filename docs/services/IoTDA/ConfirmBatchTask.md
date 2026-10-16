# ConfirmBatchTask

应用服务器可调用此接口确执行认批量任务，目前只支持task_type为firmwareUpgrade，softwareUpgrade和moduleUpgrade。如果task_id对应任务已经完成（成功、失败、部分成功，已经停止）或正在停止中，则不可以调用该接口。如果请求Body为{}，则调用该接口后会确认执行所有处于等待中状态子任务。

- 云服务：IoTDA（IoTDA）
- 接口版本：v5
- 请求方式：`POST /v5/iot/{{project_id}}/batchtasks/{{task_id}}/confirm`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --Instance-Id
    optional    string    header    **参数说明**：实例ID。物理多租下各实例的唯一标识，一般华为云租户无需携带该参数，仅在物理多租场景下从管理面访问API时需要携带该参数。您可以在IoTDA管理控制台界面，选择左侧导航栏“总览”页签查看当前实例的ID。
  --task_id
    required    string    path    **参数说明**：批量任务ID，创建批量任务时由物联网平台分配获得。
    **取值范围**：长度不超过24，只允许小写字母a到f、数字的组合。
  --targets.[N]
    optional    array<string>    body    执行批量任务的目标集合，最多支持100个目标，当task_type为firmwareUpgrade，softwareUpgrade时，此处填写device_id
```

## 请求示例

1. 执行 `hcloud IoTDA ConfirmBatchTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IoTDA ConfirmBatchTask --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "targets": [
      {}
    ]
  },
  "path": {
    "project_id": "value",
    "task_id": "value"
  }
}
```

```bash
hcloud IoTDA ConfirmBatchTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  targets.[N].target
    string    执行批量任务的目标。
  targets.[N].status
    string    目标的执行结果，为success或failure
  targets.[N].error_code
    string    操作失败的错误码
  targets.[N].error_msg
    string    操作失败的错误描述
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "targets": [
    {
      "error_code": "IOTDA.014219",
      "error_msg": "Invalid input. The target is not in the task",
      "status": "failure",
      "target": "e495cf17-ff79-4294-8f64-4d367919d665"
    },
    {
      "status": "success",
      "target": "e495cf17-ff79-4294-8f64-4d367919d677"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
