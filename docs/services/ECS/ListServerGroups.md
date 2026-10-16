# ListServerGroups

查询弹性云服务器组。

与原生的创建云服务器组接口不同之处在于该接口支持企业项目细粒度权限的校验。

- 云服务：ECS（ECS）
- 接口版本：v2
- 请求方式：`GET /v1/{{project_id}}/cloudservers/os-server-groups`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    查询返回server group数量限制。
  --marker
    optional    string    query    从marker指定的server group的下一条数据开始查询。
```

## 请求示例

```bash
hcloud ECS ListServerGroups --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  server_groups.[N].id
    string    云服务器组UUID。
  server_groups.[N].members.[N]
    array<string>    云服务器组中包含的云服务器列表。
  server_groups.[N].metadata.{*}
    string    云服务器组元数据。
  server_groups.[N].name
    string    云服务器组名称。
  server_groups.[N].policies.[N]
    array<string>    与服务器组关联的策略名称列表。当前有效的策略名称为:
    
    anti-affinity -此组中的服务器必须安排到不同的主机；
    
    affinity -此组中的服务器必须安排在同一主机上;
    
    soft-anti-affinity –如果可能, 应将此组中的服务器安排到不同的主机, 但如果无法实现, 则仍应安排它们, 而不是导致生成失败;
    
    soft-affinity -如果可能, 应将此组中的服务器安排在同一主机上, 但如果无法实现, 则仍应安排它们, 而不是导致生成失败。
  page_info.next_marker
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "server_groups": [
    {
      "id": "616fb98f-46ca-475e-917e-2563e5a8cd19",
      "members": [],
      "metadata": {},
      "name": "test",
      "policies": [
        "anti-affinity"
      ]
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
