# UpdateMaintenanceWindow

您可以根据业务需求，设置可维护时间段。建议将可维护时间段设置在业务低峰期，避免业务在维护过程中异常中断。

- 云服务：DWS（DWS）
- 接口版本：v2
- 请求方式：`PUT /v1.0/{{project_id}}/clusters/{{cluster_id}}/maintenance-window`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    **参数解释**：
    集群ID。获取方法请参见[获取集群ID](dws_02_00068.xml)。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --day
    required    string    body    **参数解释**：
    日期，范围：Mon、Tue、Wed、Thu、Fri、Sat、Sun。
    **取值范围**：
    不涉及。
  --end_time
    required    string    body    **参数解释**：
    结束时间，UTC时间，格式为HH:mm，例如：22:00。
    时间必须是整点，且开始时间和结束时间必须间隔4小时。
    **取值范围**：
    不涉及。
  --start_time
    required    string    body    **参数解释**：
    开始时间，UTC时间，格式为HH:mm，例如：22:00。
    时间必须是整点，且开始时间和结束时间必须间隔4小时。
    **取值范围**：
    不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DWS UpdateMaintenanceWindow --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DWS UpdateMaintenanceWindow --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "day": "string",
    "end_time": "string",
    "start_time": "string"
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DWS UpdateMaintenanceWindow --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
