# ListInternet

查询上网功能。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/internet`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --eip
    optional    string    query    EIP地址。
  --enterprise_project_id
    optional    string    query    企业项目ID。
  --nat_name
    optional    string    query    NAT网关名称。
```

## 请求示例

```bash
hcloud Workspace ListInternet --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  internet_infos.[N].vpc_name
    string    VPC名称。
  internet_infos.[N].subnet_id
    string    子网id。
  internet_infos.[N].subnet_name
    string    子网名称。
  internet_infos.[N].nat_id
    string    NAT id。
  internet_infos.[N].nat_name
    string    NAT名称。
  internet_infos.[N].eip
    string    弹性公网IP。
  internet_infos.[N].created_at
    string    创建时间。
  internet_infos.[N].status
    string    状态。
  internet_infos.[N].enterprise_project_id
    string    企业项目ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "internet_infos": [
    {
      "created_at": "string",
      "eip": "string",
      "enterprise_project_id": "string",
      "nat_id": "string",
      "nat_name": "string",
      "status": "string",
      "subnet_id": "string",
      "subnet_name": "string",
      "vpc_name": "string"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
