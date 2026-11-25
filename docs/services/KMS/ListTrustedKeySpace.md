# ListTrustedKeySpace

用于查询密钥空间列表

- 云服务：KMS（KMS）
- 接口版本：v2
- 请求方式：`GET /v1.0/{{project_id}}/kms/key-spaces`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --keyspace_id
    optional    string    query    **参数解释：**
    密钥空间ID，用于过滤
    **约束限制：**
    满足正则表达式^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --limit
    optional    string    query    **参数解释：**
    分页参数，每一页显示的记录数
    **约束限制：**
    数字类型
    **取值范围：**
    1-100
    **默认取值：**
    50
  --marker
    optional    string    query    **参数解释：**
    分页参数，下一页的标志
    **约束限制：**
    满足正则表达式^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --type
    optional    integer    query    **参数解释：**
    密钥空间类型，用于过滤
    **约束限制：**
    数字类型
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud KMS ListTrustedKeySpace --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud KMS ListTrustedKeySpace --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "keyspace_id": "value",
    "limit": "value",
    "marker": "value",
    "type": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud KMS ListTrustedKeySpace --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  page_info.next_marker
    string    **参数解释：**
    下一页的marker
    **取值范围：**
    不涉及
  page_info.current_count
    integer    **参数解释：**
    本页数量
    **取值范围：**
    不涉及
  keyspaces.[N].keyspace_id
    string    **参数解释：**
    密钥空间ID
    **取值范围：**
    不涉及
  keyspaces.[N].keyspace_name
    string    **参数解释：**
    密钥空间名称
    **取值范围：**
    不涉及
  keyspaces.[N].enterprise_project_id
    string    **参数解释：**
    企业项目ID
    **取值范围：**
    不涉及
  keyspaces.[N].type
    integer    **参数解释：**
    密钥空间类型
    **取值范围：**
    不涉及
  keyspaces.[N].state
    integer    **参数解释：**
    密钥空间状态
    **取值范围：**
    1：启用，2：冻结
  keyspaces.[N].description
    string    **参数解释：**
    密钥空间描述信息
    **取值范围：**
    不涉及
  keyspaces.[N].created_by
    string    **参数解释：**
    密钥空间创建人
    **取值范围：**
    不涉及
  keyspaces.[N].create_time
    string    **参数解释：**
    密钥空间创建时间
    **取值范围：**
    不涉及
  keyspaces.[N].last_modify_time
    string    **参数解释：**
    密钥空间最近更新时间
    **取值范围：**
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "keyspaces": [
    "string"
  ],
  "page_info": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
