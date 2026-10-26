# ListDocuments

查询自定义作业列表。

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`GET /v1/documents`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --creator
    optional    string    query    创建人
  --document_type
    optional    string    query    执行的作业类型
    枚举：PUBLIC/NORMAL
    默认NORMAL
  --enterprise_project_id
    optional    string    query    企业项目ID
  --limit
    optional    integer    query    分页参数：每页返回记录个数限制
  --name_like
    optional    string    query    作业名（模糊）
  --offset
    optional    string    query    偏移量
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud COC ListDocuments --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud COC ListDocuments --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "query": {
    "creator": "value",
    "document_type": "value",
    "enterprise_project_id": "value",
    "limit": 1,
    "name_like": "value",
    "offset": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud COC ListDocuments --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].total
    integer    总条数
  [N].data.[N].document_id
    string    作业uuid
  [N].data.[N].name
    string    作业名称
  [N].data.[N].create_time
    string    创建时间
  [N].data.[N].update_time
    string    更新时间
  [N].data.[N].version
    string    作业版本，如v1
  [N].data.[N].creator
    string    创建人
  [N].data.[N].modifier
    string    修改人
  [N].data.[N].enterprise_project_id
    string    企业项目id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
