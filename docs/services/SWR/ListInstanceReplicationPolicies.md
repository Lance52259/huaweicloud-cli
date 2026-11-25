# ListInstanceReplicationPolicies

获取镜像同步策略列表

- 云服务：SWR（SWR）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/instances/{{instance_id}}/replication/policies`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    企业仓库实例ID
  --limit
    optional    integer    query    返回条数，默认为10，最大值为100。**注意：offset和limit参数需要配套使用，offset必须为0或者为limit的倍数。**
  --name
    optional    string    query    名称，模糊查询
  --offset
    optional    integer    query    起始索引，默认值为0。**注意：offset和limit参数需要配套使用，offset必须为0或者为limit的倍数。**
  --order_column
    optional    string    query    排序字段，支持created_at、updated_at、name，默认为created_at
  --order_type
    optional    string    query    排序方式，支持desc、asc，默认desc; 注意：order_type需要与order_column配合使用。
  --registry_id
    optional    integer    query    仓库ID
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud SWR ListInstanceReplicationPolicies --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SWR ListInstanceReplicationPolicies --skeleton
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
    "limit": 1,
    "name": "value",
    "offset": 1,
    "order_column": "value",
    "order_type": "value",
    "registry_id": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud SWR ListInstanceReplicationPolicies --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  policies.[N].id
    integer    策略ID
  policies.[N].name
    string    策略名称
  policies.[N].description
    string    策略描述
  policies.[N].src_registry.id
    integer    The registry ID.
  policies.[N].dest_registry.id
    integer    The registry ID.
  policies.[N].dest_namespace
    string    目标命名空间名，默认为空值
  policies.[N].dest_namespace_replace_count
    integer    在镜像复制过程中，针对多路径镜像名称，可通过设置替换层级来优化仓库目录结构。支持的值为-1,0,1,2,3。dest_namespace_replace_count不传值，则默认为-1。假设原始镜像路径为 a/b/c/d/img，其中a为原始镜像的命名空间名称，目标命名空间为 ns，不同替换级别的效果如下：
    -1：替换所有级：'a/b/c/d/img' -> 'ns/img'
    0：无替换：'a/b/c/d/img' -> 'ns/a/b/c/d/img'
    1：替换1级：'a/b/c/d/img' -> 'ns/b/c/d/img'
    2：替换2级：'a/b/c/d/img' -> 'ns/c/d/img'
    3：替换3级：'a/b/c/d/img' -> 'ns/d/img'
  policies.[N].filters.[N].type
    string    过滤类型，可选name，tag
  policies.[N].filters.[N].value
    string    过滤类型对应的正则表达式(type为name时，对应的是命名空间及制品仓库，例如library/**； type为tag时，对应的是制品版本，例如：**repo和**tag； 正则表达式有多个时，用英文逗号分隔，且在最外层加{}，如library/{test,test*,*test})
  policies.[N].repo_scope_mode
    string    repo过滤类型
  policies.[N].trigger.type
    string    触发类型，老化规则只支持manual(手动)、scheduled(定时+手动)；同步策略支持manual(手动)、scheduled(定时+手动)、event_based(事件触发+手动);镜像签名支持manual(手动)、event_based(事件触发+手动)
  policies.[N].trigger.trigger_settings.cron
    string    定时设置，cron格式描述 '* * * * * *'。cron 基于 UTC 时间。
  policies.[N].override
    boolean    是否覆盖
  policies.[N].enabled
    boolean    是否启用
  policies.[N].created_at
    string    创建时间
  policies.[N].updated_at
    string    更新时间
  total
    integer    同步策略总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "policies": [
    {
      "created_at": "2020-12-03T11:55:14.338485Z",
      "description": "",
      "dest_namespace": "",
      "dest_registry": {
        "id": 11
      },
      "enabled": true,
      "filters": [
        {
          "type": "name",
          "value": "root"
        },
        {
          "type": "tag",
          "value": "**"
        }
      ],
      "id": 20,
      "name": "asfdf",
      "override": true,
      "repo_scope_mode": "regular",
      "trigger": {
        "trigger_settings": {
          "cron": ""
        },
        "type": "manual"
      },
      "updated_at": "2020-12-03T11:55:14.338485Z"
    }
  ],
  "total": 10
}
```
### 错误响应示例（HTTP 400）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
