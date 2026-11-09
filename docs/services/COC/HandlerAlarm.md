# HandlerAlarm

自动处理告警。

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`POST /v1/alarm-mgmt/alarm/{{alarm_id}}/auto-process`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --alarm_id
    required    string    path    告警ID
  --associated_task_id
    required    string    body    关联任务ID（脚本ID/作业ID）
  --associated_task_name
    required    string    body    关联任务名称（脚本名称/作业名称）
  --associated_task_type
    required    string    body    关联任务的类型
  --input_param.{*}
    required    string    body    执行参数，值为json串
  --task_type
    required    string    body    任务类型
  --associated_task_enterprise_project_id
    optional    string    body    企业项目ID
  --region_id
    optional    string    body    区域ID
  --runbook_instance_mode
    optional    string    body    作业实例模式
  --sub_task_info.sub_associated_task_id
    optional    string    body    作业、脚本的id
  --sub_task_info.sub_associated_task_name
    optional    string    body    作业、脚本的名称
  --sub_task_info.sub_associated_task_type
    optional    string    body    作业、脚本的分类：自定义、公共
  --sub_task_info.sub_task_type
    optional    string    body    子任务类型
  --target_instances.[N].batch_strategy
    optional    string    body    实例分批策略 AUTO_BATCH 自动分批，MANUAL_BATCH手动分批，NONE不分批
  --target_instances.[N].order_no
    optional    integer    body    步骤号
  --target_instances.[N].target_instances
    optional    string    body    实例信息
  --target_instances.[N].target_selection
    optional    string    body    目标选择方式，枚举值：ALL 全部实例，MANUAL 手动选择 NONE
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud COC HandlerAlarm --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud COC HandlerAlarm --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "associated_task_enterprise_project_id": "Customization",
    "associated_task_id": "Customization",
    "associated_task_name": "patch",
    "associated_task_type": "script",
    "input_param": {
      "{*}": "value"
    },
    "region_id": "string",
    "runbook_instance_mode": "mode",
    "sub_task_info": {
      "sub_associated_task_id": "string",
      "sub_associated_task_name": "string",
      "sub_associated_task_type": "CUSTOMIZATION",
      "sub_task_type": "script"
    },
    "target_instances": [
      {
        "batch_strategy": "AUTO_BATCH",
        "order_no": 0,
        "target_instances": "string",
        "target_selection": "ALL"
      }
    ],
    "task_type": "script"
  },
  "path": {
    "alarm_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud COC HandlerAlarm --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
    object    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
