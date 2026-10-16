# UpdateMaintenanceWindow

您可以根据业务需求，设置可维护时间段。建议将可维护时间段设置在业务低峰期，避免业务在维护过程中异常中断。

- 云服务：DWS（DWS）
- 接口版本：v2
- 请求方式：`PUT /v1.0/{{project_id}}/clusters/{{cluster_id}}/maintenance-window`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud DWS UpdateMaintenanceWindow --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DWS UpdateMaintenanceWindow --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "day": "value",
    "end_time": "value",
    "start_time": "value"
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DWS UpdateMaintenanceWindow --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
