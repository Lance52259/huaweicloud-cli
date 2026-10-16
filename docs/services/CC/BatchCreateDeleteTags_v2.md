# BatchCreateDeleteTags

批量创建和删除标签。此API为历史API，请优先使用《 创建云连接实例标签》、《 创建带宽包标签》、《 删除云连接实例标签》、《 删除带宽包标签》。

- 云服务：CC（CC）
- 接口版本：v2
- 请求方式：`POST /v3/{{domain_id}}/ccaas/{{resource_type}}/{{resource_id}}/tags/action`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    帐号ID
  --resource_id
    required    string    path    资源ID
  --resource_type
    required    string    path    资源类型:
    - cloud-connection: 云连接
    - bandwidth-package: 带宽包
  --action
    optional    string    body    动作。|- create：创建。 delete：删除。
  --tags.[N].key
    optional    string    body    键
  --tags.[N].value
    optional    string    body    值
```

## 请求示例

1. 执行 `hcloud CC BatchCreateDeleteTags/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CC BatchCreateDeleteTags/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "action": "value",
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ]
  },
  "path": {
    "domain_id": "value",
    "resource_id": "value",
    "resource_type": "value"
  }
}
```

```bash
hcloud CC BatchCreateDeleteTags/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
