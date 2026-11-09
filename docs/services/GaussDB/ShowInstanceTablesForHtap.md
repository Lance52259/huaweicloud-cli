# ShowInstanceTablesForHtap

查询HTAP主实例数据表列表。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/htap/tables`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    required    string    header    **参数解释**：
    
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
    
    HTAP标准版实例ID，严格匹配UUID规则。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    只能由英文字母、数字组成，后缀为in17，且长度为36个字符。
    
    **默认取值**：
    
    不涉及。
  --limit
    optional    string    query    **参数解释**：
    
    查询记录数。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    100。
  --offset
    optional    string    query    **参数解释**：
    
    索引位置，偏移量。从第一条数据偏移offset条数据后开始查询（偏移0条数据，表示从第一条数据开始查询），必须为数字，不能为负数。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    0。
  --filter_type
    required    string    body    **参数解释**：
    
    表黑白名单设置。include_tables：白名单，exclude_tables：黑名单。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及。
  --source_instance_id
    required    string    body    **参数解释**：
    
    需要查询数据库的源实例ID，严格匹配UUID规则。
    
    **约束限制**：
    
    只能由英文字母、数字组成，且长度为36个字符。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及。
  --database_tables.[N].database
    optional    string    body    **参数解释**：
    
    查询的数据库名称。
    
    **约束限制**：
    
    支持英文大小写字母、数字、下划线。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及。
  --database_tables.[N].tables.[N]
    optional    array<string>    body    **参数解释**：
    
    查询的数据表名称。
    
    **约束限制**：
    
    支持英文大小写字母、数字、下划线。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及。
  --selected_tables.[N].database
    optional    string    body    **参数解释**：
    
    查询的数据库名称。
    
    **约束限制**：
    
    支持英文大小写字母、数字、下划线。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及。
  --selected_tables.[N].tables.[N]
    optional    array<string>    body    **参数解释**：
    
    查询的数据表名称。
    
    **约束限制**：
    
    支持英文大小写字母、数字、下划线。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud GaussDB ShowInstanceTablesForHtap --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB ShowInstanceTablesForHtap --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "database_tables": [
      {
        "database": "string",
        "tables": [
          {}
        ]
      }
    ],
    "filter_type": "string",
    "selected_tables": [
      {
        "database": "string",
        "tables": [
          {}
        ]
      }
    ],
    "source_instance_id": "string"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": "value",
    "offset": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud GaussDB ShowInstanceTablesForHtap --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  tables.[N]
    array<string>    **参数解释**：
    
    数据库表名称。
    
    **默认取值**：
    
    不涉及。
  total_count
    integer    **参数解释**：
    
    数据库数量。
    
    **默认取值**：
    
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "tables": [
    "test_table1",
    "test_table2",
    "test_table3",
    "test_table4",
    "test_table5",
    "test_table6"
  ],
  "total_count": 6
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DBS.200022",
  "error_msg": "实例不存在"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "DBS.280292",
  "error_msg": "数据库用户名非法"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
