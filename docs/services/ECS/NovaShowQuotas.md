# NovaShowQuotas

查询配额，包括云服务器、CPU、内存等计算资源的规格。

提供user_id参数，对应user执行相应操作，获取指定user的quota配置。

- 云服务：ECS（ECS）
- 接口版本：v2
- 请求方式：`GET /v2.1/{{project_id}}/os-quota-sets/{{project_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --OpenStack-API-Version
    optional    string    header    微版本头
  --user_id
    optional    string    query    用户ID，如果指定的用户不存在，返回系统默认quota。
```

## 请求示例

```bash
hcloud ECS NovaShowQuotas --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  quota_set.cores
    integer    vcpu数量配额。
  quota_set.fixed_ips
    integer    固定IP数量配额，目前不支持此参数。
  quota_set.floating_ips
    integer    浮动IP数量配额，目前不支持此参数。
  quota_set.id
    string    project的UUID。
  quota_set.injected_file_content_bytes
    integer    注入文件的文件大小配额，单位字节。
  quota_set.injected_file_path_bytes
    integer    注入文件的路径大小配额，单位字节。
  quota_set.injected_files
    integer    注入文件数量配额。
  quota_set.instances
    integer    云服务器数量配额。
  quota_set.key_pairs
    integer    密钥对数量配额，目前不支持此参数。
  quota_set.metadata_items
    integer    元数据数量配额。
  quota_set.ram
    integer    内存配额，单位MB。
  quota_set.security_group_rules
    integer    每个安全组的规则配额，目前不支持此参数。
  quota_set.security_groups
    integer    安全组数量配额，目前不支持此参数。
  quota_set.server_group_members
    integer    云服务器组大小配额。
  quota_set.server_groups
    integer    云服务器组数量配额。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "quota_set": {
    "cores": 20,
    "fault_domain_members": 200,
    "fixed_ips": 40,
    "floating_ips": 10,
    "id": "d9ebe43510414ef590a4aa158605329e",
    "injected_file_content_bytes": 10240,
    "injected_file_path_bytes": 255,
    "injected_files": 5,
    "instances": 20,
    "key_pairs": 100,
    "metadata_items": 128,
    "ram": 51200,
    "security_group_rules": 20,
    "security_groups": 50,
    "server_group_members": 10,
    "server_groups": 10
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
