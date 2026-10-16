# BatchDeletePtrRecords

批量删除反向解析。本接口为原子操作，所有记录应全部删除成功或全部失败。

- 云服务：DNS（DNS）
- 接口版本：v2
- 请求方式：`DELETE /v2.1/reverse/floatingips`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --floatingip_ids.[N]
    optional    array<string>    body    待删除反向解析记录ID列表。
    最多支持50个。
```

## 请求示例

1. 执行 `hcloud DNS BatchDeletePtrRecords --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DNS BatchDeletePtrRecords --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "floatingip_ids": [
      {}
    ]
  }
}
```

```bash
hcloud DNS BatchDeletePtrRecords --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
