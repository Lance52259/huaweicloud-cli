# ShowSecurityCheckConfig

查询安全体检定时配置信息。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/security-check/config`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --enterprise_project_id
    optional    string    query    **参数解释**:
    企业项目ID，用于过滤不同企业项目下的资产。获取方式请参见[获取企业项目ID](hss_02_0027.xml)。
    如需查询所有企业项目下的资产请传参“all_granted_eps”。
    **约束限制**:
    开通企业项目功能后才需要配置企业项目ID参数。
    **取值范围**:
    字符长度1-256位
    **默认取值**:
    0，表示默认企业项目（default）。
```

## 请求示例

```bash
hcloud HSS ShowSecurityCheckConfig --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  task_id
    integer    定时任务ID，前台只保存，不显示
  status
    boolean    体检状态，是否开启
  check_period_type
    string    体检周期类型：day-按天，week-按周
  day_period
    integer    按天的周期
  week_period.[N]
    array<string>    按周的周期,选中的日期放入此列表，取值包含：mon,tue,wed,thu,fri,sat,sun
  hour
    integer    体检时间：小时
  content.[N]
    array<string>    体检内容，取值包含：asset,vul,baseline,event
  host_id_list.[N]
    array<string>    已选服务器ID列表
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "check_period_type": "day",
  "content": [
    "asset",
    "vul",
    "baseline",
    "event"
  ],
  "day_period": 1,
  "host_id_list": [
    "xxx"
  ],
  "hour": 1,
  "status": true,
  "task_id": 11,
  "week_period": [
    "mon"
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
