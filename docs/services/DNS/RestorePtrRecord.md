# RestorePtrRecord

将弹性公网IP的反向解析记录恢复为默认值。

- 云服务：DNS（DNS）
- 接口版本：v2
- 请求方式：`PATCH 03 /v2/reverse/floatingips/{{region}}:{{floatingip_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --floatingip_id
    required    string    path    弹性公网IP（EIP）的ID。
  --region
    required    string    path    域名所属的区域。
  --ptrdname
    required    object    body    反向解析记录对应的域名。  此处值为null。
```

## 请求示例

1. 执行 `hcloud DNS RestorePtrRecord --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DNS RestorePtrRecord --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "ptrdname": "value"
  },
  "path": {
    "floatingip_id": "value",
    "region": "value"
  }
}
```

```bash
hcloud DNS RestorePtrRecord --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
