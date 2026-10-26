# ListDesktopPoolsByUsers

该接口用于查询用户所关联的桌面池列表

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/desktop-pools/statistics/by-users`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    用于分页查询，返回桌面数量限制。取值范围0-10，默认值是10。
  --offset
    optional    integer    query    用于分页查询，查询的起始记录序号，从0开始。
  --user_ids
    optional    array<string>    query    待查询的用户id列表
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Workspace ListDesktopPoolsByUsers --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace ListDesktopPoolsByUsers --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "user_ids": [
      "value1"
    ]
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Workspace ListDesktopPoolsByUsers --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  users.[N].user_id
    string    用户id
  users.[N].desktop_pool_count
    integer    桌面池数
  users.[N].desktop_pools.[N].desktop_pool_id
    string    桌面池id
  users.[N].desktop_pools.[N].desktop_pool_name
    string    桌面池名称
  users.[N].desktop_pools.[N].is_attached
    boolean    是否分配了桌面
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "users": [
    {
      "desktop_pools": [
        {
          "desktop_pool_id": "1ad74b36-0de7-45fe-aed3-6cb047d69e99",
          "desktop_pool_name": "yay-test",
          "is_attached": false
        }
      ],
      "user_id": "user_id"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
