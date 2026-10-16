# ListSqlRecommendRules

获取SQL限流推荐规则

- 云服务：GaussDBforopenGauss（GaussDBforopenGauss）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/limit-task/recommend-rule`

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
  --instance_id
    required    string    path    **参数解释**:
    实例ID，此参数是用户创建实例的唯一标识。
    **约束限制**:
    不涉及。
    **取值范围**:
    只能由英文字母、数字组成，且长度为36个字符。
    **默认取值**:
    不涉及。
  --recommend_count
    optional    integer    body    **参数解释**:
    推荐规则返回条数。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
  --recommend_type
    optional    string    body    **参数解释**:
    推荐类型。
    **约束限制**:
    不涉及。
    **取值范围**:
    - all：全部
    - exec_count：执行次数
    - avg_exec_time：平均执行时间
    - max_exec_time：最大执行时间
    
    **默认取值**:
    all
  --use_ops_tunnel
    optional    boolean    body    **参数解释**:
    是否使用紧急通道。
    **约束限制**:
    不涉及。
    **取值范围**:
    - true：开启紧急通道
    - false：关闭紧急通道
    
    **默认取值**:
    false
```

## 请求示例

1. 执行 `hcloud GaussDBforopenGauss ListSqlRecommendRules --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforopenGauss ListSqlRecommendRules --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "recommend_count": 1,
    "recommend_type": "value",
    "use_ops_tunnel": true
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDBforopenGauss ListSqlRecommendRules --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  recommend_rules.[N].recommend_type
    string    **参数解释**:
    推荐类型。
    **取值范围**:
    - all：全部
    - exec_count：执行次数
    - avg_exec_time：平均执行时间
    - max_exec_time：最大执行时间
  recommend_rules.[N].sql_id
    string    **参数解释**:
    SQL ID。
    **取值范围**:
    不涉及。
  recommend_rules.[N].sql_model
    string    **参数解释**:
    SQL模板。
    **取值范围**:
    不涉及。
  recommend_rules.[N].sql_keyword
    string    **参数解释**:
    SQL关键字。
    **取值范围**:
    不涉及。
  recommend_rules.[N].sql_type
    string    **参数解释**:
    SQL类型。
    **取值范围**:
    - SELECT
    - INSERT
    - UPDATE
    - DELETE
    - MERGE
    - OTHER
  recommend_rules.[N].database
    string    **参数解释**:
    数据库名称。
    **取值范围**:
    不涉及。
  recommend_rules.[N].avg_exec_time
    number    **参数解释**:
    平均执行时间。
    **取值范围**:
    不涉及。
  recommend_rules.[N].max_exec_time
    number    **参数解释**:
    最长执行时间。
    **取值范围**:
    不涉及。
  recommend_rules.[N].exec_count
    integer    **参数解释**:
    执行次数。
    **取值范围**:
    不涉及。
  total_count
    integer    **参数解释**:
    推荐总数。
    **取值范围**:
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "recommend_rules": [
    {
      "avg_exec_time": 125.6,
      "database": "mydb",
      "exec_count": 1024,
      "max_exec_time": 350.2,
      "recommend_type": "exec_count",
      "sql_id": "1234567890",
      "sql_keyword": "select,name,value,sys_config,where,name,limit",
      "sql_model": "select name,value from sys_config where name = ? limit ?",
      "sql_type": "SELECT"
    },
    {
      "avg_exec_time": 580.3,
      "database": "mydb",
      "exec_count": 256,
      "max_exec_time": 1200.5,
      "recommend_type": "avg_exec_time",
      "sql_id": "9876543210",
      "sql_keyword": "update,orders,set,status,where,id",
      "sql_model": "update orders set status = ? where id = ?",
      "sql_type": "UPDATE"
    },
    {
      "avg_exec_time": 210.8,
      "database": "mydb",
      "exec_count": 128,
      "max_exec_time": 3500,
      "recommend_type": "max_exec_time",
      "sql_id": "5678901234",
      "sql_keyword": "select,from,large_table,where,created_at,order,by,id,limit",
      "sql_model": "select * from large_table where created_at \u003e ? order by id limit ?",
      "sql_type": "SELECT"
    }
  ],
  "total_count": 3
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
