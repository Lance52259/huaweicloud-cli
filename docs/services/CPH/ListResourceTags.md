# ListResourceTags

查询资源标签列表。

- 云服务：CPH（CPH）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/{{resource_type}}/{{resource_id}}/tags`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --resource_id
    required    string    path    资源ID。
  --resource_type
    required    string    path    资源类型。
    
    - cph-server，云手机服务器
    [- elastic-cloud-phone, 弹性云手机实例](tag:hws_test)
```

## 请求示例

```bash
hcloud CPH ListResourceTags --cli-profile=profileName --project_id=value --resource_id=value --resource_type=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  tags.[N].key
    string    键。
    
    - 最大长度127个unicode字符。         
    - 不能为空，可以包含任意语种字母、数字、空格和_.：=+-@，不能以_sys_开头。
    [- 弹性云手机不包含等号（=）。](tag:hws_test)
  tags.[N].value
    string    值列表。
    
    - 每个值最大长度255个unicode字符。
    - 不能为空，可以包含任意语种字母、数字、空格和_.：=+-@，但首尾不能含有空格。
    [- 弹性云手机不包含等号（=）。](tag:hws_test)
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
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
