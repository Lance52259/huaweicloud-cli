# ShowTaurusDbTxnProgress

根据事务ID列表查询对应事务的执行进度，目前仅支持查询回滚事务的执行进度。


- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/nodes/{{node_id}}/txn-progress`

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
    required    string    path    **参数解释**：
    
    节点ID。
    
    获取方法请参见[查询实例详情](https://support.huaweicloud.com/api-taurusdb/ShowGaussMySqlInstanceInfoUnifyStatus.html)。
    
    **约束限制**：
    
    节点角色必须为主节点。
    
    **取值范围**：
    
    只能由英文字母、数字组成，前面为UUID，后缀为no07，长度为36个字符。
    
    **默认取值**：
    
    不涉及。
  --action
    required    string    body    **参数解释**：
    指定查询的事务动作类型。 
    **约束限制**：
     不涉及。
    **取值范围**：
     rollback：查询事务的回滚进度。 
    **默认取值**：
      rollback。
  --limit
    optional    integer    body    **参数解释**：
    
    查询记录数。
    
    **约束限制**：
    
    必须为整数，不能为负数。
    
    **取值范围**：
    
    1-100。
    
    **默认取值**：
    
    100。
  --offset
    optional    integer    body    **参数解释**：  
    
    索引位置，偏移量。从第一条数据偏移offset条数据后开始查询。  
    
    **约束限制**：  
    
    必须为整数，不能为负数。  
    
    **取值范围**：  
    
    ≥0。
    
    **默认取值**：  
    
    0。
  --transaction_ids.[N]
    optional    array<string>    body    **参数解释**：
      事务唯一标识列表。
      - 列表为空/不传：将执行全量查询，并根据limit和offset分页参数返回当前所有处于执行中的事务信息。
      - 列表不为空：将精确匹配并返回transaction_ids中指定的事务信息，此时分页参数（limit/offset）无效。
    **约束限制**：
      单次查询最多支持100个事务ID。
    **取值范围**：
      符合事务ID格式的字符串列表。
```

## 请求示例

1. 执行 `hcloud GaussDB ShowTaurusDbTxnProgress --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB ShowTaurusDbTxnProgress --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "action": "value",
    "limit": 1,
    "offset": 1,
    "transaction_ids": [
      {}
    ]
  },
  "path": {
    "instance_id": "value",
    "node_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDB ShowTaurusDbTxnProgress --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  transactions.[N].trx_id
    string    **参数解释**：
    事务的唯一标识。
    **取值范围**：
    不涉及。
  transactions.[N].estimated_remaining_time
    integer    **参数解释**：
    预计剩余完成时间（秒）。
    **取值范围**：
    ＞0。
  transactions.[N].trx_mysql_thread_id
    integer    **参数解释**：
    用户会话线程ID。
    **取值范围**：
    不涉及。
  transactions.[N].trx_query
    string    **参数解释**：
    额外信息，通常是正在执行的语句。
    **取值范围**：
    不涉及。
  transactions.[N].trx_started
    string    **参数解释**：
    事务开始时间。
    **取值范围**：
    不涉及。
  transactions.[N].trx_rows_modified
    integer    **参数解释**：
    事务修改的行数。
    **取值范围**：
    ≥0。
  total_count
    integer    **参数解释**：
    满足查询条件的事务记录总数。
    **取值范围**：
    0~100。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "total_count": 2,
  "transactions": [
    {
      "estimated_remaining_time": 120,
      "trx_id": "txn1",
      "trx_mysql_thread_id": 2075425,
      "trx_query": "select sleep(1000)",
      "trx_rows_modified": 0,
      "trx_started": "2026-04-30T18:00:00Z"
    },
    {
      "estimated_remaining_time": 0,
      "trx_id": "txn2",
      "trx_mysql_thread_id": 2075426,
      "trx_query": "show processlist",
      "trx_rows_modified": 0,
      "trx_started": "2026-04-30T18:05:00Z"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
