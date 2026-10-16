# ListAliases

查询一个密钥关联的所有别名

- 云服务：KMS（KMS）
- 接口版本：v2
- 请求方式：`GET /v1.0/{{project_id}}/kms/aliases`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --key_id
    optional    string    query    密钥ID
  --limit
    optional    string    query    指定查询返回记录条数
  --marker
    optional    string    query    分页查询起始位置标识
```

## 请求示例

```bash
hcloud KMS ListAliases --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].aliases.[N].domain_id
    string    账号ID
  [N].aliases.[N].key_id
    string    密钥ID
  [N].aliases.[N].alias
    string    别名
  [N].aliases.[N].alias_urn
    string    别名资源定位符
  [N].aliases.[N].create_time
    string    创建时间
  [N].aliases.[N].update_time
    string    更新时间
  [N].page_info.next_marker
    string    下一页的查询标志
  [N].page_info.current_count
    integer    本页返回条目数量
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "aliases": [
    {
      "alias": "kms-1234",
      "alias_urn": "kms:cn-north-7:3bab8e245e854f68af5967c00dd43127:alias:kms-1234",
      "create_time": "2024-04-01T00:00:00Z",
      "domain_id": "3bab8e245e854f68af5967c00dd43127",
      "key_id": "bb6a3d22-dc93-47ac-b5bd-88df7ad35f1e",
      "update_time": "2024-04-01T00:00:00Z"
    }
  ],
  "page_info": {
    "current_count": 1,
    "next_marker": ""
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
