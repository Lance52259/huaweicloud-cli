# ListSqlPatch

查看全量的SQL Patch信息。

- 云服务：GaussDBforopenGauss（GaussDBforopenGauss）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/list-sql-patch`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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
  --limit
    required    integer    body    **参数解释**:
    查询记录数。
    **约束限制**:
    不能为负数。
    **取值范围**:
    最小值为1，最大值为1000。
    **默认取值**:
    20
  --offset
    required    integer    body    **参数解释**:
    索引位置，偏移量。从第一条数据偏移offset条数据后开始查询。
    **约束限制**:
    不涉及。
    **取值范围**:
    大于等于0的整数。
    **默认取值**:
    0
  --instance_id
    optional    string    body    **参数解释**:
    实例ID，与路径参数instance_id一致。
    **约束限制**:
    不涉及。
    **取值范围**:
    只能由英文字母、数字组成，且长度为36个字符。
    **默认取值**:
    不涉及。
  --query_info.abort_patch
    optional    boolean    body    **参数解释**:
    Patch类型。
    **取值范围**:
    - true：Abort Patch
    - false：非Abort Patch
  --query_info.enabled
    optional    boolean    body    **参数解释**:
    Patch是否生效。
    **取值范围**:
    - true：生效
    - false：不生效
  --query_info.node_id
    optional    string    body    **参数解释**:
    节点ID。
    **取值范围**:
    不涉及。
  --query_info.patch_name
    optional    string    body    **参数解释**:
    SQL Patch名称。
    **取值范围**:
    不涉及。
  --query_info.sql_id
    optional    string    body    **参数解释**:
    unique_sql_id。
    **取值范围**:
    不涉及。
  --query_info.sql_text
    optional    string    body    **参数解释**:
    SQL文本。
    **取值范围**:
    不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud GaussDBforopenGauss ListSqlPatch --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforopenGauss ListSqlPatch --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "instance_id": "cc6fd964d93f4003851dfc29d57d30a5in14",
    "limit": 20,
    "offset": 0,
    "query_info": {
      "abort_patch": false,
      "enabled": false,
      "node_id": "96e50db109374a3991e3af7b81cd328fno14",
      "patch_name": "patch1",
      "sql_id": "2323132323",
      "sql_text": "select pg_sleep(5);"
    }
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud GaussDBforopenGauss ListSqlPatch --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  sql_patch_infos.[N].patch_name
    string    **参数解释**:
    Patch名称。
    **取值范围**:
    不涉及。
  sql_patch_infos.[N].sql_id
    string    **参数解释**:
    unique_sql_id，标识SQL文本的ID。
    **取值范围**:
    不涉及。
  sql_patch_infos.[N].enabled
    boolean    **参数解释**:
    Patch是否生效。
    **取值范围**:
    - true：生效
    - false：不生效
  sql_patch_infos.[N].patch_status
    string    **参数解释**:
    Patch的状态。d表示SQL ID模式，h表示SQL Hash模式。
    **取值范围**:
    - d：SQL ID模式
    - h：SQL Hash模式
  sql_patch_infos.[N].abort_patch
    boolean    **参数解释**:
    是否为Abort Patch。
    **取值范围**:
    - true：是
    - false：否
  sql_patch_infos.[N].hint
    string    **参数解释**:
    Patch内容（Hint文本）。
    **取值范围**:
    不涉及。
  sql_patch_infos.[N].sql_text
    string    **参数解释**:
    SQL文本。
    **取值范围**:
    不涉及。
  sql_patch_infos.[N].node_id
    string    **参数解释**:
    SQL Patch所属的节点。主备版为主DN，分布式版为CN。
    **取值范围**:
    不涉及。
  total
    integer    **参数解释**:
    返回的SQL Patch数量。
    **取值范围**:
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "sql_patch_infos": [
    {
      "abort_patch": false,
      "enabled": true,
      "hint": "indexscan(t1)",
      "node_id": "96e50db109374a3991e3af7b81cd328fno14",
      "patch_name": "patch_1",
      "patch_status": "d",
      "sql_id": "2311517824",
      "sql_text": "select pg_sleep(5);"
    },
    {
      "abort_patch": true,
      "enabled": true,
      "hint": "",
      "node_id": "96e50db109374a3991e3af7b81cd328fno14",
      "patch_name": "patch_2",
      "patch_status": "d",
      "sql_id": "2311517825",
      "sql_text": "select pg_sleep(7);"
    },
    {
      "abort_patch": true,
      "enabled": true,
      "hint": "",
      "node_id": "96e50db109374a3991e3af7b81cd328fno14",
      "patch_name": "patch_3",
      "patch_status": "h",
      "sql_id": "2311517826",
      "sql_text": "select pg_sleep(7);"
    }
  ],
  "total": 3
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DBS.2xxxxx",
  "error_msg": "Cannot accept sql patches with duplicate unique sql id."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
