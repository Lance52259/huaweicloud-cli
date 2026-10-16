# ListAz2Migrate

查询实例可迁移到的可用区。

- 云服务：DDS（DDS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/migrate/az`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID。
```

## 请求示例

```bash
hcloud DDS ListAz2Migrate --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  az_list.[N].code
    string    可用区ID。
  az_list.[N].description
    string    可用区描述。
  az_list.[N].status
    string    当前可用区的的状态。
    - ENABLED，表示该可用区（组合）可用。
    - DISABLED，表示该可用区（组合）不可用。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "az_list": [
    {
      "code": "az3xahz",
      "description": "可用区3",
      "status": "DISABLED"
    },
    {
      "code": "az1xahz,az2xahz,az3xahz",
      "description": "可用区1,可用区2,可用区3",
      "status": "ENABLED"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
