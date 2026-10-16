# ListOuDetails

查询OU列表。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/ous`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    用于分页查询，返回桌面数量限制。如果不指定，则返回所有符合条件的桌面。
  --offset
    optional    integer    query    用于分页查询，查询的起始记录序号，从0开始。
  --ou_name
    optional    string    query    OU名称。
```

## 请求示例

```bash
hcloud Workspace ListOuDetails --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  ous.[N].id
    string    ouid。
  ous.[N].domain_id
    string    域id。
  ous.[N].domain
    string    域名称。
  ous.[N].ou_name
    string    OU名称。
  ous.[N].ou_dn
    string    ouDn。
  ous.[N].description
    string    描述。
  total_count
    integer    OU总记录数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "ous": [
    {
      "description": "",
      "domain": "wksmanager.wks.com",
      "domain_id": "wksmanager.wks.com",
      "id": "2c90833f7f435594017f446a684b0017",
      "ou_name": "wggou"
    }
  ],
  "total_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
