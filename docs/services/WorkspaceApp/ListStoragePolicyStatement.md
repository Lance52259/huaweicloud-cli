# ListStoragePolicyStatement

查询存储目录访问权限策略。

- 云服务：WorkspaceApp（WorkspaceApp）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/storages-policy/actions/list-statements`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    单次查询的大小[1-100]。
  --offset
    optional    integer    query    查询的偏移量。
```

## 请求示例

```bash
hcloud WorkspaceApp ListStoragePolicyStatement --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    总数。
  items.[N].policy_statement_id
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
  items.[N].actions.[N]
    array<string>    客户端访问存储可操作的权限合集。
    * `PutObject` -  上传、修改、重命名、移动。
    * `GetObject` - 下载。
    * `DeleteObject` - 删除。
  items.[N].roam_actions.[N]
    array<string>    云端访问存储可操作的权限合集。
    * `PutObject` -  上传、修改、重命名、移动。
    * `GetObject` - 下载。
    * `DeleteObject` - 删除。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 4,
  "items": [
    {
      "policy_statement_id": "DEFAULT_4",
      "roam_actions": [
        "GetObject"
      ]
    },
    {
      "actions": [
        "PutObject",
        "DeleteObject"
      ],
      "policy_statement_id": "DEFAULT_3",
      "roam_actions": [
        "PutObject",
        "DeleteObject",
        "GetObject"
      ]
    },
    {
      "actions": [
        "GetObject"
      ],
      "policy_statement_id": "DEFAULT_2",
      "roam_actions": [
        "PutObject",
        "DeleteObject",
        "GetObject"
      ]
    },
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
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
