# PushEvents

该接口用于上报事件或告警至AOM，同时支持清除告警信息。

- 云服务：AOM（AOM）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/push/events`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --enterprise-project-id
    optional    string    header    告警所属的企业项目id。获取方式请参见：[获取企业项目ID](aom_04_0024.xml)。
    如果不传该参数值，默认为default企业项目，ID为0。
  --action
    optional    string    query    接口请求动作：
    - 不传或者传其他值：代表上报告警或事件动作。该参数值默认为空，即默认上报告警或事件。
    - clear：代表清除告警动作。
  --events.[N].metadata.{*}
    required    string    body    待上报的事件或者告警的详细信息，为key:value键值对形式。支持如下必填字段：
    - event_name：事件或者告警名称，类型为String；
    - event_severity：事件或告警级别。类型为String，支持四种级别：
       - Critical：紧急
       - Major：重要
       - Minor：次要
       - Info：提示
    - event_type：事件或告警类别。类型为String，支持两种类别：
      - event：告警事件
      - alarm：普通告警
    - resource_provider：事件对应云服务名称。类型为String；
    
    - resource_type：事件对应资源类型。类型为String；
    
    - resource_id：事件对应资源信息。类型为String。
    metadata中的value长度为1到2048字符串。
  --events.[N].annotations.{*}
    optional    object    body    事件或者告警附加字段，可以为空。
  --events.[N].attach_rule.{*}
    optional    object    body    事件或者告警预留字段，可以为空。
  --events.[N].ends_at
    optional    integer    body    指定清除的事件或者告警清除的时间。仅支持UTC毫秒级时间戳。默认值为0，表示没有清除告警。
    
    例如：2024-10-16 16:03:01需要通过工具转换成UTC毫秒级时间戳：1702759381000
    
    当action值为clear时，即清除告警时需要时指定该参数。
  --events.[N].id
    optional    string    body    事件或者告警id，产生事件或告警时，系统会自动生成。
    
    当action值为clear时，即清除告警时需要时指定该参数。上报事件或告警时无需传入该参数。
  --events.[N].starts_at
    optional    integer    body    指定上报的事件或者告警产生的时间。仅支持UTC毫秒级时间戳。
    
    例如：2024-10-16 16:03:01需要通过工具转换成UTC毫秒级时间戳：1702759381000
    
    当action值为空时，即上报事件或告警时需要时指定该参数。
  --events.[N].timeout
    optional    integer    body    指定AOM自动清除超期告警的时间，最长清除时间不超过15天。单位：毫秒数，一分钟则填写为60000。例如该时间设置为5天的告警，对应毫秒数：7200 * 60000（即：5天 * 24小时 * 60分钟 * 60000毫秒）。如果上报告警时没指定该时间，则默认清除时间为15天。
    当action值为clear时，即清除告警时不需要指定该参数。
```

## 请求示例

1. 执行 `hcloud AOM PushEvents/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AOM PushEvents/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "events": [
      {
        "annotations": {
          "{*}": "value"
        },
        "attach_rule": {
          "{*}": "value"
        },
        "ends_at": 1,
        "id": "value",
        "metadata": {
          "{*}": "value"
        },
        "starts_at": 1,
        "timeout": 1
      }
    ]
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "action": "value"
  }
}
```

```bash
hcloud AOM PushEvents/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 错误响应示例（HTTP 400）

```json
{
  "error_code": "AOM.0400",
  "error_msg": "parse eventParam failed",
  "error_type": "SC_BAD_REQUEST"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
