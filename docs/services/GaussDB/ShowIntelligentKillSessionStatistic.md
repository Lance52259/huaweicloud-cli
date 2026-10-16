# ShowIntelligentKillSessionStatistic

预览智能Kill会话结果。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/intelligent-kill-session/statistic`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    **参数解释**：
    
    请求语言类型。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - en-us
    - zh-cn
    
    **默认取值**：
    
    en-us。
  --instance_id
    required    string    path    **参数解释**：
    
    实例ID，此参数是实例的唯一标识。
    
    获取方法请参见[查询实例列表](https://support.huaweicloud.com/api-taurusdb/ListGaussMySqlInstancesUnifyStatus.html)。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    只能由英文字母、数字组成，后缀为in07，长度为36个字符。
    
    **默认取值**：
    
    不涉及。
  --node_id
    required    string    query    **参数解释**：
    
    节点ID，此参数是节点的唯一标识。
    
    获取方法请参见[查询实例详情](https://support.huaweicloud.com/api-taurusdb/ShowGaussMySqlInstanceInfoUnifyStatus.html)。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    只能由英文字母、数字组成，后缀为no07，长度为36个字符。
    
    **默认取值**：
    
    不涉及。
```

## 请求示例

```bash
hcloud GaussDB ShowIntelligentKillSessionStatistic --cli-profile=profileName --project_id=value --instance_id=value --node_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  statistics.[N].keyword
    string    **参数解释**：
    
    预览智能Kill会话SQL模板关键字。
    
    **取值范围**：
    
    不涉及。
  statistics.[N].example_sql_text
    string    **参数解释**：
    
    预览智能Kill会话中的SQL模板命中的首个会话正在执行的SQL语句。
    
    **取值范围**：
    
    不涉及。
  statistics.[N].ids.[N]
    array<integer>    **参数解释**：
    
    预览智能Kill会话中的SQL模板命中的会话线程ID列表。
  statistics.[N].count
    integer    **参数解释**：
    
    预览智能Kill会话中的SQL模板命中的会话个数。
    
    **取值范围**：
    
    >=0。
  statistics.[N].total_time
    number    **参数解释**：
    
    预览智能Kill会话中的SQL模板命中的会话总执行时间，单位为秒。
    
    **取值范围**：
    
    >=0。
  statistics.[N].avg_time
    number    **参数解释**：
    
    预览智能Kill会话中的SQL模板命中的会话平均执行时间，单位为秒。
    
    **取值范围**：
    
    >=0。
  statistics.[N].max_time
    number    **参数解释**：
    
    预览智能Kill会话中的SQL模板命中的会话中最长会话执行时间，单位为秒。
    
    **取值范围**：
    
    >=0。
  statistics.[N].strategy
    string    **参数解释**：
    
    预览智能Kill会话中的SQL模板命中Kill会话策略。
    
    **取值范围**：
    
    - top3_time: 以每组内会话最长的执行时长排序，选择排名前三的组内会话进行Kill。
    - top3_count: 以每组内会话数量排序，选择排名前三的组内会话进行Kill。
    - top3_avg_time: 以每组内会话平均执行时长排序，选择排名前三的组内会话进行Kill。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "statistics": [
    {
      "avg_time": 3.8,
      "count": 5,
      "example_sql_text": "SELECT code, (SELECT SLEEP(550)) FROM test.coupons LIMIT 1",
      "ids": [
        1866445,
        1866450,
        1866462,
        1866457,
        1866494
      ],
      "keyword": "SELECT~code~SELECT~SLEEP~FROM~test~coupons~LIMIT",
      "max_time": 5,
      "strategy": "top3_time",
      "total_time": 19
    },
    {
      "avg_time": 2.6666666666666665,
      "count": 3,
      "example_sql_text": "SELECT u.username, o.total_price FROM test.users u JOIN test.orders o ON u.id = o.user_id WHERE (SELECT SLEEP(450)) = 0 LIMIT 1",
      "ids": [
        1866447,
        1866481,
        1866490
      ],
      "keyword": "SELECT~u~username~o~total_price~FROM~test~users~u~JOIN~test~orders~o~ON~u~id~o~user_id~WHERE~SELECT~SLEEP~LIMIT",
      "max_time": 5,
      "strategy": "top3_time",
      "total_time": 8
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
