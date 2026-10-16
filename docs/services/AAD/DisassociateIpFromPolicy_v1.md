# DisassociateIpFromPolicy

策略解绑防护对象

- 云服务：AAD（AAD）
- 接口版本：v1
- 请求方式：`POST /v1/cnad/policies/{{policy_id}}/unbind`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --policy_id
    required    string    path    策略id
  --id_list.[N]
    required    array<string>    body    防护ip的id列表
  --package_id
    required    string    body    实例id
```

## 请求示例

1. 执行 `hcloud AAD DisassociateIpFromPolicy/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AAD DisassociateIpFromPolicy/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "id_list": [
      {}
    ],
    "package_id": "value"
  },
  "path": {
    "policy_id": "value"
  }
}
```

```bash
hcloud AAD DisassociateIpFromPolicy/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
