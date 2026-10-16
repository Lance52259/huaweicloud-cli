# ListObsBuckets

获取obs桶列表。

- 云服务：EG（EG）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/subscriptions/obsbuckets`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    每页显示的条目数量，不能小于1或大于1000
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询，偏移量不能小于0
  --sort
    optional    string    query    指定查询排序
```

## 请求示例

```bash
hcloud EG ListObsBuckets --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    总数
  size
    integer    本页数量
  items.[N].responseHeaders
    object    响应头
  items.[N].originalHeaders
    object    请求头
  items.[N].statusCode
    integer    状态
  items.[N].bucketName
    string    桶名称
  items.[N].owner.displayName
    string    显示名称
  items.[N].owner.id
    string    用户的DomainID，即帐号ID
  items.[N].creationDate
    string    桶的创建时间
  items.[N].location
    string    桶的位置信息
  items.[N].storageClass
    object    对象的存储类型
  items.[N].metadata
    object    桶元数据
  items.[N].acl
    object    桶ACL
  items.[N].bucketStorageClass
    object    桶的存储类型
  items.[N].bucketType
    string    桶类型
  items.[N].requestId
    string    请求id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
