# ListFirewallTags

查询租户在指定Project中实例类型的所有资源标签集合

- 云服务：VPC（VPC）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/firewalls/tags`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    功能说明：查询记录数
    取值范围：1-1000
    约束：默认为1000
  --offset
    optional    integer    query    功能说明：索引位置， 从第一条数据偏移offset条数据后开始查询
    约束：默认为0（偏移0条数据，表示从第一条数据开始查询），必须为数字，不能为负数
```

## 请求示例

```bash
hcloud VPC ListFirewallTags/v3 --cli-profile=profileName --project_id=value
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
  "request_id": "65ae533b-f32c-49df-9b5d-e55eda8f2c25",
  "tags": [
    {
      "key": "key1",
      "values": [
        "value1",
        "value2"
      ]
    },
    {
      "key": "key2",
      "values": [
        "value2"
      ]
    },
    {
      "key": "key3",
      "values": [
        "value3"
      ]
    },
    {
      "key": "key4",
      "values": [
        "value4"
      ]
    },
    {
      "key": "key5",
      "values": [
        "value5"
      ]
    },
    {
      "key": "keyyyy",
      "values": [
        "value2"
      ]
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
