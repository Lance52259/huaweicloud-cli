# ListDedicatedHostTypes

查询某一AZ内可用的专属主机类型。

- 云服务：DeH（DeH）
- 接口版本：v1
- 请求方式：`GET /v1.0/{{project_id}}/availability-zone/{{availability_zone}}/dedicated-host-types`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --availability_zone
    required    string    path    AZ。
  --limit
    optional    string    query    查询返回云服务器列表当前页面的数量。
  --marker
    optional    string    query    以单页最后一条专属主机的host_type作为分页标记
```

## 请求示例

```bash
hcloud DeH ListDedicatedHostTypes --cli-profile=profileName --project_id=value --availability_zone=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  dedicated_host_types.[N].host_type
    string    专属主机类型。
  dedicated_host_types.[N].host_type_name
    string    专属主机类型名字。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "dedicated_host_types": [
    {
      "host_type": "General",
      "host_type_name": "General Computing"
    },
    {
      "host_type": "m1",
      "host_type_name": "Memory-optimized"
    },
    {
      "host_type": "h2",
      "host_type_name": "High performance"
    },
    {
      "host_type": "d1",
      "host_type_name": "Disk intensive"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
