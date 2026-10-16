# ShowEnterpriseProjects

查询当前项目下的所有集群的企业项目ID。

- 云服务：CDM（CDM）
- 接口版本：v1
- 请求方式：`GET /v1.1/{{project_id}}/enterprise-projects`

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
hcloud CDM ShowEnterpriseProjects --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  resources.[N].cluster_id
    string    集群ID
  resources.[N].sys_tags.[N].value
    string    企业项目ID
  resources.[N].sys_tags.[N].key
    string    该值目前固定为“_sys_enterprise_project_id”
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "resources": [
    {
      "cluster_id": "2b2a676f-0b91-4ad5-8c24-ec61be586fd1",
      "sys_tags": [
        {
          "key": "_sys_enterprise_project_id",
          "value": "1ce45885-4033-40d2-bdde-d4dbaceb387d"
        }
      ]
    },
    {
      "cluster_id": "387f8b24-c4b0-4211-97fe-745d0e88dc88",
      "sys_tags": [
        {
          "key": "_sys_enterprise_project_id",
          "value": 0
        }
      ]
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
