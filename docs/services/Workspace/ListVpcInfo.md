# ListVpcInfo

查询vpc。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/vpcs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
```

## 请求示例

```bash
hcloud Workspace ListVpcInfo --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  vpcs.[N].status
    string    vpc status。
  vpcs.[N].id
    string    vpcId。
  vpcs.[N].name
    string    vpc 名。
  vpcs.[N].created_at
    string    vpc创建时间。
  vpcs.[N].cidr
    string    vpc可用子网的范围。
  vpcs.[N].tenant_id
    string    租户Id。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "vpcs": [
    {
      "cidr": "192.168.0.0/16",
      "created_at": "2020-06-15T03:18:19Z",
      "id": "0822226d-cfc3-4794-957d-e22ccf9d83c6",
      "name": "testVpc",
      "status": "OK",
      "tenant_id": "0701429a2500d2972f1ec00c09d96798"
    },
    {
      "cidr": "192.168.0.1/16",
      "created_at": "2020-06-15T03:18:19Z",
      "id": "210a7165-439f-46ea-96a8-3ba3981b6f49",
      "name": "testVpc",
      "status": "OK",
      "tenant_id": "165591746067422e93383dc0c1fe8c66"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
