# ListAddressGroupTags

查询租户在指定Project中实例类型的所有资源标签集合

- 云服务：VPC（VPC）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/address-groups/tags`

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
hcloud VPC ListAddressGroupTags/v3 --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  tags.[N].key
    string    功能说明：标签键
    约束：key不能为空
  tags.[N].values.[N]
    array<string>    功能描述：标签值列表。
    如果values为空列表，则表示any_value（查询任意value）。value之间为或的关系。
  request_id
    string    请求ID
  total_count
    integer    资源数量
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "request_id": "a0252d78-4c11-4e72-9705-0661e3545ba7",
  "tags": [
    {
      "key": "key1",
      "value": "value1"
    },
    {
      "key": "key2",
      "value": "value2"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
