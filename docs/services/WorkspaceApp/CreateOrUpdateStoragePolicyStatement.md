# CreateOrUpdateStoragePolicyStatement

新增或更新存储目录访问权限自定义策略(已存在自定义策略时会对已有策略更新)。

- 云服务：WorkspaceApp（WorkspaceApp）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/storages-policy/actions/create-statements`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --roam_actions.[N]
    required    array<string>    body    云端访问存储可操作的权限合集，不允许为空。
    * `PutObject` -  上传、修改、重命名、移动。
    * `DeleteObject` - 删除。
    * `GetObject` - 下载 。         
    注：PutObject和DeleteObject必须同时设置,不支持仅设置其中一个。
  --actions.[N]
    optional    array<string>    body    客户端访问存储可操作的权限合集
    允许为空，为空时配置了该策略的用户，通过云办公客户端接入后仅可查看文件列表，不可上传下载。
    * `PutObject` -  上传、修改、重命名、移动。
    * `DeleteObject` - 删除。
    * `GetObject` - 下载。
    注：PutObject和DeleteObject必须同时设置,不支持仅设置其中一个。
```

## 请求示例

1. 执行 `hcloud WorkspaceApp CreateOrUpdateStoragePolicyStatement --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WorkspaceApp CreateOrUpdateStoragePolicyStatement --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "actions": [
      {}
    ],
    "roam_actions": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud WorkspaceApp CreateOrUpdateStoragePolicyStatement --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  policy_statement_id
    string    支持的访问策略，内置如下四种策略:
    * `DEFAULT_1`：`客户端访问存储` - 上传、下载; `云端访问存储` - 读写。
      - action: PutObject、DeleteObject、GetObject
      - roam_action: PutObject、DeleteObject、GetObject
    * `DEFAULT_2`：`客户端访问存储` - 下载; `云端访问存储` - 读写。
      - action: GetObject
      - roam_action: PutObject、DeleteObject、GetObject
    * `DEFAULT_3`：`客户端访问存储` - 上传; `云端访问存储` - 读写。
      - action: PutObject、DeleteObject
      - roam_action: PutObject、DeleteObject、GetObject
    * `DEFAULT_4`：`客户端访问存储` - 仅可查看列表,不允许上传下载; `云端访问存储` - 只读。
      - action: 
      - roam_action: GetObject
  actions.[N]
    array<string>    客户端访问存储可操作的权限合集。
    * `PutObject` -  上传、修改、重命名、移动。
    * `GetObject` - 下载。
    * `DeleteObject` - 删除。
  roam_actions.[N]
    array<string>    云端访问存储可操作的权限合集。
    * `PutObject` -  上传、修改、重命名、移动。
    * `GetObject` - 下载。
    * `DeleteObject` - 删除。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "actions": [
    "PutObject",
    "DeleteObject",
    "GetObject"
  ],
  "policy_statement_id": "DEFAULT_1",
  "roam_actions": [
    "PutObject",
    "DeleteObject",
    "GetObject"
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
