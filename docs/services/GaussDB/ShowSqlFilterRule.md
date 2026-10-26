# ShowSqlFilterRule

查询SQL限流规则。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/sql-filter/rules`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言。
  --instance_id
    required    string    path    实例ID。
  --node_id
    required    string    query    节点ID。
  --sql_type
    optional    string    query    SQL限流类型，取值为SELECT、UPDATE、DELETE，不区分大小写；若不传则默认查询所有类型的限流规则。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud GaussDB ShowSqlFilterRule --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB ShowSqlFilterRule --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "node_id": "value",
    "sql_type": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud GaussDB ShowSqlFilterRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  node_id
    string    节点ID
  sql_filter_rules.[N].sql_type
    string    Sql限流类型。
    
    取值范围：
    - SELECT
    - UPDATE
    - DELETE
  sql_filter_rules.[N].patterns.[N].pattern
    string    **参数解释**：
    
    SQL限流规则。
    
    **取值范围**：
    
    由一个或多个关键字（最多为128个关键字）组成，关键字之间通过"~"分隔符分开，如select~from~t1。规则中不能包含‘\’、中英文逗号、‘~~’，不能以‘~’结尾。
  sql_filter_rules.[N].patterns.[N].max_concurrency
    integer    **参数解释**：
    
    最大并发数。
    
    **取值范围**：
    
    不涉及。
  sql_filter_rules.[N].patterns.[N].cur_concurrency
    integer    **参数解释**：
    
    当前并发数。
    
    **取值范围**：
    
    0 - 4294967296。
  sql_filter_rules.[N].patterns.[N].cur_reject
    integer    **参数解释**：
    
    当前拦截次数。
    
    **取值范围**：
    
    0 - 4294967296。
  sql_filter_rules.[N].patterns.[N].create_at
    integer    **参数解释**：
    
    SQL限流规则创建时间。
    
    **取值范围**：
    
    0 - 9223372036854775807。
  sql_filter_rules.[N].patterns.[N].expire_at
    integer    **参数解释**：
    
    SQL限流规则失效时间。
    
    **取值范围**：
    
    0 - 9223372036854775807。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "node_id": "c01a5645eb2c4fb6a9373542f5366e50no07",
  "sql_filter_rules": [
    {
      "patterns": [
        {
          "create_at": 1753254394,
          "cur_concurrency": 0,
          "cur_reject": 0,
          "expire_at": 9223372036854775807,
          "max_concurrency": 0,
          "pattern": "select~from~t1"
        },
        {
          "create_at": 1753254394,
          "cur_concurrency": 0,
          "cur_reject": 0,
          "expire_at": 9223372036854775807,
          "max_concurrency": 10,
          "pattern": "select~from~t2~where~id"
        }
      ],
      "sql_type": "SELECT"
    },
    {
      "patterns": [
        {
          "create_at": 1753254394,
          "cur_concurrency": 0,
          "cur_reject": 0,
          "expire_at": 9223372036854775807,
          "max_concurrency": 0,
          "pattern": "update~t1"
        },
        {
          "create_at": 1753254394,
          "cur_concurrency": 0,
          "cur_reject": 0,
          "expire_at": 9223372036854775807,
          "max_concurrency": 10,
          "pattern": "update~t2~where~id"
        }
      ],
      "sql_type": "UPDATE"
    },
    {
      "patterns": [
        {
          "create_at": 1753254394,
          "cur_concurrency": 0,
          "cur_reject": 0,
          "expire_at": 9223372036854775807,
          "max_concurrency": 0,
          "pattern": "delete~from"
        }
      ],
      "sql_type": "DELETE"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
