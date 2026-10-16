# UntagResource

从指定资源中删除具有指定主键的任何标签。您可以将标签绑定到组织中的账号、组织单元、根和策略。此操作只能由组织的管理账号调用。

- 云服务：Organizations（Organizations）
- 接口版本：v1
- 请求方式：`POST /v1/organizations/resources/{{resource_id}}/untag`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Security-Token
    optional    string    header    如果正在使用临时安全凭据，则此header是必需的，该值是临时安全凭据的安全令牌（会话令牌）。
  --resource_id
    required    string    path    根、组织单元、账号或策略的唯一标识符（ID）。
  --tag_keys.[N]
    required    array<string>    body    标签的标识或名称。
```

## 请求示例

1. 执行 `hcloud Organizations UntagResource --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Organizations UntagResource --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "tag_keys": [
      {}
    ]
  },
  "path": {
    "resource_id": "value"
  }
}
```

```bash
hcloud Organizations UntagResource --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
