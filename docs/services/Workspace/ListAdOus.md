# ListAdOus

查询AD里的OU列表。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/ad-ous`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --domain
    optional    string    query    域，默认查询主域。
  --limit
    optional    integer    query    用于分页查询，返回桌面数量限制。如果不指定，则返回所有符合条件的桌面。
  --offset
    optional    integer    query    用于分页查询，查询的起始记录序号，从0开始。
```

## 请求示例

```bash
hcloud Workspace ListAdOus --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  ou_infos.[N].ou_name
    string    名称。
  ou_infos.[N].ou_dn
    string    域名地址。
  total_count
    integer    OU总记录数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "ou_infos": [
    {
      "ou_dn": "OU=UserOU,DC=vdesktop,DC=huawei,DC=com",
      "ou_name": "wksmanager"
    }
  ],
  "total_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
