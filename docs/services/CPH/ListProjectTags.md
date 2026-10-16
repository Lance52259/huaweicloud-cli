# ListProjectTags

查询租户在指定区域和资源类型的所有标签集合。

- 云服务：CPH（CPH）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/{{resource_type}}/tags`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --resource_type
    required    string    path    资源类型。
    
    - cph-server，云手机服务器
    [- elastic-cloud-phone, 弹性云手机实例](tag:hws_test)
  --limit
    optional    integer    query    每页返回的资源个数。取值范围：1~100（默认值为100），一般设置为10、20、50。
  --offset
    optional    integer    query    索引位置，从第一条数据偏移offset条数据后开始查询，默认为0（偏移0条数据，表示从第一条数据开始查询）,必须为数字，不能为负数
```

## 请求示例

```bash
hcloud CPH ListProjectTags --cli-profile=profileName --project_id=value --resource_type=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  tags.[N].key
    string    键。
    
    - 最大长度127个unicode字符。
    
    - key不能为空。
  tags.[N].values.[N]
    array<string>    值列表。
    
    - 最多10个value。
    
    - value不允许重复。
    
    - 每个值最大长度255个unicode字符。
    
    - 如果values为空则表示any_value。
    
    - value之间为或的关系。
  total_count
    integer    标签总数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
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
        "value1",
        "value2"
      ]
    }
  ],
  "total_count": 1001
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
