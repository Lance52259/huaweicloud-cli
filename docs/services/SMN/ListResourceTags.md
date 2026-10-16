# ListResourceTags

查询指定实例的标签信息。

- 云服务：SMN（SMN）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/{{resource_type}}/{{resource_id}}/tags`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --resource_id
    required    string    path    资源ID。
    
    获取resource_id的方法：
    
    当resource_type为“smn_topic”时，
    手动添加请求消息头“X-SMN-RESOURCEID-TYPE=name”，资源ID即为topic名称。
    不添加请求消息头，通过“查询资源实例”，获取资源ID。
    当resource_type为“smn_sms”时，resource_id为签名ID。您可在控制台获取。
  --resource_type
    required    string    path    资源类型
    目前有:
    smn_topic，主题
    smn_sms，短信
    smn_application，移动推送
```

## 请求示例

```bash
hcloud SMN ListResourceTags --cli-profile=profileName --project_id=value --resource_id=value --resource_type=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  tags.[N].key
    string    键。
    
    - 最大长度128个unicode字符。
    
    - key不能为空。
  tags.[N].value
    string    值。
    
    - 每个值最大长度256个unicode字符。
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
      "value": "value3"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
