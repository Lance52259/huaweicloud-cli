# ShowAlarmStatistics

实例告警信息汇总统计。

- 云服务：GaussDBforopenGauss（GaussDBforopenGauss）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/alarm-statistics`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    **参数解释**:
    语言。
    **约束限制**:
    不涉及。
    **取值范围**:
    - zh-cn 
    - en-us
    
    **默认取值**:
    en-us
  --start_time
    required    string    query    **参数解释**:
    查询开始时间。
    **约束限制**:
    最多可以统计最近7天的数据。
    **取值范围**:
    格式为“yyyy-mm-ddThh:mm:ssZ”。其中，T指某个时间的开始；Z指时区偏移量，例如北京时间偏移显示为+0800。
    **默认取值**:
    不涉及。
  --top_num
    required    integer    query    **参数解释**:
    告警数量最多的实例的个数。
    **约束限制**:
    不涉及。
    **取值范围**:
    取值必须大于0。
    **默认取值**:
    5
```

## 请求示例

```bash
hcloud GaussDBforopenGauss ShowAlarmStatistics --cli-profile=profileName --project_id=value --start_time=value --top_num=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_alarm_count
    integer    **参数解释**:
    告警总数。
    **取值范围**:
    不涉及。
  ring_percentage
    number    **参数解释**:
    环比比率。
    **取值范围**:
    值为0表示环比没有变化，值为空表示上一周期没有告警。
  instance_alarm_level_statistics.[N].instance_id
    string    **参数解释**:
    实例ID。
    **取值范围**:
    只能由英文字母、数字组成，且长度为36个字符。
  instance_alarm_level_statistics.[N].instance_name
    string    **参数解释**:
    实例名称。
    **取值范围**:
    不涉及。
  instance_alarm_level_statistics.[N].total_count
    integer    **参数解释**:
    告警总数。
    **取值范围**:
    不涉及。
  instance_alarm_level_statistics.[N].alarm_level_statistics.[N].count
    integer    **参数解释**:
    告警数量。
    **取值范围**:
    不涉及。
  instance_alarm_level_statistics.[N].alarm_level_statistics.[N].level_name
    string    **参数解释**:
    告警级别名称。
    **取值范围**:
    - critical
    - major
    - minor
    - notice
  total_alarm_level_statistics.[N].count
    integer    **参数解释**:
    告警数量。
    **取值范围**:
    不涉及。
  total_alarm_level_statistics.[N].level_name
    string    **参数解释**:
    告警级别名称。
    **取值范围**:
    - critical
    - major
    - minor
    - notice
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "instance_alarm_level_statistics": [
    {
      "alarm_level_statistics": [
        {
          "count": 48,
          "level_name": "critical"
        },
        {
          "count": 48,
          "level_name": "major"
        },
        {
          "count": 0,
          "level_name": "minor"
        },
        {
          "count": 0,
          "level_name": "notice"
        }
      ],
      "instance_id": "565f961efa7c4a90bb1ac4585feaeae9in14",
      "instance_name": "gauss-chenxu210",
      "total_count": 96
    },
    {
      "alarm_level_statistics": [
        {
          "count": 48,
          "level_name": "critical"
        },
        {
          "count": 48,
          "level_name": "major"
        },
        {
          "count": 0,
          "level_name": "minor"
        },
        {
          "count": 0,
          "level_name": "notice"
        }
      ],
      "instance_id": "466cc8ef46c24d6991d51227e07ebc92in14",
      "instance_name": "gauss-c537",
      "total_count": 96
    },
    {
      "alarm_level_statistics": [
        {
          "count": 48,
          "level_name": "critical"
        },
        {
          "count": 48,
          "level_name": "major"
        },
        {
          "count": 0,
          "level_name": "minor"
        },
        {
          "count": 0,
          "level_name": "notice"
        }
      ],
      "instance_id": "51f3cd9335664a4aaf8b9bc7f445e18ein14",
      "instance_name": "gauss-3621",
      "total_count": 96
    },
    {
      "alarm_level_statistics": [
        {
          "count": 48,
          "level_name": "critical"
        },
        {
          "count": 48,
          "level_name": "major"
        },
        {
          "count": 0,
          "level_name": "minor"
        },
        {
          "count": 0,
          "level_name": "notice"
        }
      ],
      "instance_id": "ea7e9403e49d40a6b5575de9fcc46583in14",
      "instance_name": "gauss-ha-iec",
      "total_count": 96
    },
    {
      "alarm_level_statistics": [
        {
          "count": 48,
          "level_name": "critical"
        },
        {
          "count": 48,
          "level_name": "major"
        },
        {
          "count": 0,
          "level_name": "minor"
        },
        {
          "count": 0,
          "level_name": "notice"
        }
      ],
      "instance_id": "e538d7fde3c8472b805e26248635b434in14",
      "instance_name": "gauss-iec-logger",
      "total_count": 96
    }
  ],
  "ring_percentage": -0.85,
  "total_alarm_count": 671,
  "total_alarm_level_statistics": [
    {
      "count": 336,
      "level_name": "critical"
    },
    {
      "count": 335,
      "level_name": "major"
    },
    {
      "count": 0,
      "level_name": "minor"
    },
    {
      "count": 0,
      "level_name": "notice"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
