# ListWorkspaces

查询工作空间详情。

- 云服务：DataArtsInsight（DataArtsInsight）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/instances/{{instance_id}}/workspaces`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID。
  --limit
    optional    integer    query    返回条目数。不传该参数时，默认查询前10条信息。
    取值范围：[0,1000]
    默认值：10
  --name
    optional    string    query    工作空间名称。支持模糊查询。
    取值范围：[0,100]
  --offset
    optional    integer    query    返回条目的起始offset。
    取值范围：[0,1000]
    默认值：0
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DataArtsInsight ListWorkspaces --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsInsight ListWorkspaces --skeleton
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
    "offset": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DataArtsInsight ListWorkspaces --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    总条目数。
  page_data.[N].configs.{*}
    string    configs
  page_data.[N].create_time
    integer    工作空间的创建时间。
  page_data.[N].create_user
    string    工作空间的创建者。
  page_data.[N].description
    string    工作空间的描述信息。
  page_data.[N].domain_id
    string    domainId
  page_data.[N].eps_id
    string    工作空间所属企业项目ID。
  page_data.[N].id
    string    工作空间ID
  page_data.[N].instance_id
    string    实例ID。
  page_data.[N].is_default
    integer    是否设置为默认空间。
    0/1?
  page_data.[N].name
    string    工作空间名称。
  page_data.[N].owner_name
    string    工作空间所有者名称。
  page_data.[N].project_id
    string    工作空间所属的项目ID。
  page_data.[N].update_time
    integer    工作空间的更新时间。
  page_data.[N].update_user
    string    工作空间的更新责任人。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 17,
  "page_data": [
    {
      "configs": "configs",
      "create_time": 1676984980510,
      "create_user": "xxxxxx",
      "description": "Description workspace information",
      "domain_id": "xxxxxxx",
      "eps_id": "xxxxxxxxxx",
      "id": "xxxxxxxxxxxxx",
      "instance_id": "xxxx7d17c41c414dabaa08f47c7dxxxx",
      "is_default": 1,
      "name": "Example workspace name",
      "owner_name": "xxxxxx",
      "project_id": "xxxxxxxb4dac4055888643b3xxxxxx",
      "update_time": 1687167926377,
      "update_user": "xxxxxxxx"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
