# ListRule

获取权限策略列表

- 云服务：UCS（UCS）
- 接口版本：v1
- 请求方式：`GET /v1/permissions/rules`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --limit
    optional    integer    query    分页获取列表时，页的大小，默认为-1
  --offset
    optional    integer    query    分页获取列表时，起始偏移量，默认为0
  --order
    optional    string    query    分页获取列表时，排序方向，支持 desc 和 asc
  --order_by
    optional    string    query    分页获取列表时，排序参数，支持 create_at 和 update_at
```

## 请求示例

1. 执行 `hcloud UCS ListRule --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud UCS ListRule --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "limit": 1,
    "offset": 1,
    "order": "value",
    "order_by": "value"
  }
}
```

```bash
hcloud UCS ListRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  items.[N].kind
    string    API类型。
  items.[N].apiVersion
    string    API版本，固定值“v1”，该值不可修改。
  items.[N].metadata.uid
    string    资源ID
  items.[N].metadata.name
    string    资源名称
  items.[N].metadata.generateName
    string    当未提供name时，服务器使用的前缀来生成唯一名称
  items.[N].metadata.namespace
    string    命名空间
  items.[N].metadata.labels.{*}
    string    标签
  items.[N].metadata.annotations.{*}
    string    注解
  items.[N].metadata.creationTimestamp
    string    创建时间
  items.[N].metadata.updateTimestamp
    string    更新时间
  items.[N].metadata.resourceVersion
    string    资源内部版本
  items.[N].metadata.generation
    string    资源期望状态的代数
  items.[N].metadata.managedFields.[N].manager
    string    管理者的名称
  items.[N].metadata.managedFields.[N].operation
    string    记录导致此条目创建的操作类型，只能是 Apply 或 Update 两种操作类型
  items.[N].metadata.managedFields.[N].apiVersion
    string    该管理者定义字段时所依据的资源 API 版本
  items.[N].metadata.managedFields.[N].time
    string    此管理条目被创建或最后一次更新的时间戳
  items.[N].metadata.managedFields.[N].fieldsType
    string    固定为 "FieldsV1"，标记字段结构格式
  items.[N].metadata.managedFields.[N].fieldsV1
    object    用于存储实际被管理的字段信息
  items.[N].metadata.ownerReferences.[N].apiVersion
    string    标识引用对象的API版本
  items.[N].metadata.ownerReferences.[N].kind
    string    引用对象的类型
  items.[N].metadata.ownerReferences.[N].name
    string    引用对象的名称
  items.[N].metadata.ownerReferences.[N].uid
    string    引用对象的uid
  items.[N].metadata.ownerReferences.[N].controller
    boolean    如果为true，表示该引用指向管理该资源的控制器
  items.[N].metadata.ownerReferences.[N].blockOwnerDeletion
    boolean    当为true且拥有者有名为"foregroundDeletion"的finalizer 时，会阻止拥有者被删除，直到这个引用被移除
  items.[N].spec.iamUserIDs.[N]
    array<string>    权限策略关联的IAM用户信息
  items.[N].spec.type
    string    权限策略类型，只允许四种类型：readonly/develop/admin/custom
  items.[N].spec.contents.[N].verbs.[N]
    array<string>    动作列表
  items.[N].spec.contents.[N].resources.[N]
    array<string>    资源列表
  items.[N].spec.description
    string    权限策略描述信息
  total
    integer    所有页的结果的总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "items": [
    {
      "metadata": {
        "creationTimestamp": "2023-10-08 09:15:36.526016 +0000 UTC",
        "name": "admin",
        "uid": "3dcdef78-65bb-11ee-bdf2-0255ac100033",
        "updateTimestamp": "2023-10-08 09:15:36.526016 +0000 UTC"
      },
      "spec": {
        "contents": [
          {
            "resources": [
              "*"
            ],
            "verbs": [
              "*"
            ]
          }
        ],
        "iamUserIDs": [
          "873395a21c8d4d8ba9e37d6d32debc41"
        ],
        "type": "admin"
      }
    }
  ],
  "total": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
