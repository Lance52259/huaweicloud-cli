# ListDatabaseObjects

查询数据库对象。
**约束限制**：
集群guestAgent插件大于等于8.2.1.1开始支持。

- 云服务：DWS（DWS）
- 接口版本：v2
- 请求方式：`GET /v1/{{project_id}}/clusters/{{cluster_id}}/db-manager/objects`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    **参数解释**：
    集群ID。获取方法请参见[获取集群ID](dws_02_00068.xml)。
    **约束限制**：
    必须是有效的dws集群ID。
    **取值范围**：
    36位UUID。
    **默认取值**：
    不涉及。
  --type
    required    string    query    **参数解释**：
    对象类型。
    **约束限制**：
    不涉及。
    **取值范围**：
    DATABASE、SCHEMA、TABLE、VIEW、COLUMN、FUNCTION、SEQUENCE、NODEGROUP
    **默认取值**：
    null
  --database
    optional    string    query    **参数解释**：
    数据库名。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --is_fine_grained_disaster
    optional    string    query    **参数解释**：
    是否细粒度容灾。
    **约束限制**：
    不涉及。
    **取值范围**：
    true|false
    **默认取值**：
    不涉及。
  --limit
    optional    integer    query    **参数解释**：
    分页大小。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    1000
  --name
    optional    string    query    **参数解释**：
    对象名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --offset
    optional    integer    query    **参数解释**：
    分页偏移量，从0开始，页数减1。
    **约束限制**：
    不涉及。
    **取值范围**：
    大于等于0。
    **默认取值**：
    0
  --schema
    optional    string    query    **参数解释**：
    模式名。
    **约束限制**：
    当对象类型为TABLE、VIEW、COLUMN、FUNCTION、SEQUENCE时必选。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --table
    optional    string    query    **参数解释**：
    表名。
    **约束限制**：
    对象类型为COLUMN时必选。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DWS ListDatabaseObjects --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DWS ListDatabaseObjects --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  },
  "query": {
    "database": "value",
    "is_fine_grained_disaster": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "schema": "value",
    "table": "value",
    "type": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DWS ListDatabaseObjects --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  type
    string    **参数解释**：
    类型。
    **取值范围**：
    DATABASE、SCHEMA、TABLE、VIEW、COLUMN、FUNCTION、SEQUENCE、NODEGROUP
  object_list.[N].obj_name
    string    **参数解释**：
    对象名称。
    **取值范围**：
    不涉及。
  count
    string    **参数解释**：
    对象总条数。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": "2",
  "object_list": [
    {
      "obj_name": "gaussdb"
    },
    {
      "obj_name": "postgres"
    }
  ],
  "type": "DATABASE"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
