# ListDeviceAlarms

获取设备告警列表

- 云服务：HiLens（HiLens）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/alarm-manager/alarms`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --device_id
    optional    string    query    设备ID
  --limit
    optional    integer    query    每页显示的条目数量，取值范围1~100，默认为100
  --offset
    optional    integer    query    查询的起始位置，取值范围为非负整数，默认为0
```

## 请求示例

```bash
hcloud HiLens ListDeviceAlarms/v1 --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    满足条件的设备告警总数
  data.[N].id
    string    设备告警记录ID
  data.[N].name
    string    设备告警名称
  data.[N].alarm_id
    integer    设备告警ID
  data.[N].level
    string    设备告警等级，紧急告警(critical)，严重告警(major)，一般告警(minor)
  data.[N].platform
    string    设备平台
  data.[N].impact
    string    设备告警的影响
  data.[N].detail
    string    设备告警详情内容
  data.[N].reason
    string    设备告警原因
  data.[N].deal_suggestion
    string    设备告警处理建议
  data.[N].create_time
    integer    创建时间（时间戳）
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
