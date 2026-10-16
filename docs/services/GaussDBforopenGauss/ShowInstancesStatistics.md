# ShowInstancesStatistics

实例状态统计。

- 云服务：GaussDBforopenGauss（GaussDBforopenGauss）
- 接口版本：v3
- 请求方式：`GET /v3/instances-statistics`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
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
```

## 请求示例

```bash
hcloud GaussDBforopenGauss ShowInstancesStatistics --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    **参数解释**:
    实例总数。
    **取值范围**:
    不涉及。
  instances_statistics.[N].status
    string    **参数解释**:
    实例状态。
    **取值范围**:
    - normal：实例状态正常。
    - abnormal：实例状态异常。
    - creating：实例创建中。
    - createfail：实例创建失败。
    - shutdown：实例已关机。
    - deleted：实例已删除。
  instances_statistics.[N].count
    integer    **参数解释**:
    实例数量。
    **取值范围**:
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "instances_statistics": [
    {
      "count": 1,
      "status": "normal"
    },
    {
      "count": 2,
      "status": "abnormal"
    },
    {
      "count": 3,
      "status": "creating"
    },
    {
      "count": 4,
      "status": "createfail"
    }
  ],
  "total_count": "10,"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
