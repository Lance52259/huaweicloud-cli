# CreateResourceTag

一个资源上最多有10个标签。此接口为幂等接口：创建时，如果创建的标签已经存在（key相同），则覆盖。

- 云服务：SMN（SMN）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/{{resource_type}}/{{resource_id}}/tags`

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
    required    string    path    资源类型，目前有:
    
    smn_topic，主题
    
    smn_sms，短信
    
    smn_application，移动推送
  --tag.key
    required    string    body    键。
    
    - 最大长度128个unicode字符。
    
    - key不能为空。
  --tag.value
    required    string    body    值。
    
    - 每个值最大长度256个unicode字符。
```

## 请求示例

1. 执行 `hcloud SMN CreateResourceTag --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SMN CreateResourceTag --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "tag": {
      "key": "value",
      "value": "value"
    }
  },
  "path": {
    "project_id": "value",
    "resource_id": "value",
    "resource_type": "value"
  }
}
```

```bash
hcloud SMN CreateResourceTag --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
